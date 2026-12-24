package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// These tests spawn small sh scripts as stand-in daemons. XDG_CONFIG_HOME
// points at a temp dir so daemon.log does not land in the user's config.

const waitFor = 10 * time.Second

func newManager(t *testing.T, script string) *DaemonManager {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m, err := NewDaemonManager([]string{"sh", "-c", script})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.StopDaemon)
	return &m
}

func TestStartDaemonFailsForMissingBinary(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m, err := NewDaemonManager([]string{"/nonexistent/go-librespot"})
	if err != nil {
		t.Fatal(err)
	}
	err = m.StartDaemon()
	if err == nil || !strings.Contains(err.Error(), "failed to start daemon") {
		t.Fatalf("err = %v", err)
	}
}

func TestStderrTailShowsRunningDaemonOutput(t *testing.T) {
	m := newManager(t, `echo 'line one' >&2; echo 'line two' >&2; exec sleep 30`)
	if m.StderrTail() != nil && len(m.StderrTail()) != 0 {
		t.Fatal("tail should be empty before start")
	}
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(waitFor)
	for {
		tail := m.StderrTail()
		if len(tail) == 2 {
			if tail[0] != "line one" || tail[1] != "line two" {
				t.Fatalf("tail = %q", tail)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("tail never filled: %q", tail)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestCrashingDaemonIsRestartedThenReported(t *testing.T) {
	m := newManager(t, `echo 'cannot log in' >&2; exit 1`)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-m.RestartFailErrorChannel:
		if !strings.Contains(err.Error(), "max daemon retry breached") || !strings.Contains(err.Error(), "cannot log in") {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(waitFor):
		t.Fatal("no restart failure reported")
	}
}

func TestStopDaemonBeforeStartIsHarmless(t *testing.T) {
	m := newManager(t, `exit 0`)
	m.StopDaemon()
	m.StopDaemon()
}

func TestStoppedDaemonIsNotRestarted(t *testing.T) {
	m := newManager(t, `echo up >&2; exec sleep 30`)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	m.StopDaemon()
	select {
	case err := <-m.RestartFailErrorChannel:
		t.Fatalf("a deliberate stop was reported as a failure: %v", err)
	case <-time.After(500 * time.Millisecond):
	}
}

// pidScript appends a line to $LOG on start and on exit, so a test can count
// the processes started and the ones still running.
const pidScript = `echo start >> "$LOG"; trap 'echo stop >> "$LOG"; exit 0' TERM INT; while :; do sleep 0.05; done`

func logCount(t *testing.T, path, word string) int {
	t.Helper()
	b, _ := os.ReadFile(path)
	return strings.Count(string(b), word+"\n")
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitFor)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func logManager(t *testing.T, script string) (*DaemonManager, string) {
	t.Helper()
	log := filepath.Join(t.TempDir(), "log")
	t.Setenv("LOG", log)
	return newManager(t, script), log
}

func TestCleanExitIsRestarted(t *testing.T) {
	m, log := logManager(t, `echo start >> "$LOG"; sleep 0.1; exit 0`)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "restart after a clean exit", func() bool { return logCount(t, log, "start") >= 2 })
}

func TestCleanExitsHitTheLimitWithAReadableError(t *testing.T) {
	m := newManager(t, `exit 0`)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-m.RestartFailErrorChannel:
		msg := err.Error()
		if !strings.Contains(msg, "max daemon retry breached") || !strings.Contains(msg, "exited unexpectedly") || strings.Contains(msg, "%!") || strings.Contains(msg, "nil") {
			t.Fatalf("err = %q", msg)
		}
	case <-time.After(waitFor):
		t.Fatal("no restart failure reported")
	}
}

func TestSigtermFromOutsideIsRestarted(t *testing.T) {
	m, log := logManager(t, pidScript)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "first start", func() bool { return logCount(t, log, "start") == 1 })
	time.Sleep(100 * time.Millisecond) // let the trap be installed
	mu.Lock()
	proc := m.daemonProcess
	mu.Unlock()
	pid := proc.cmd.Process.Pid
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "restart after SIGTERM", func() bool { return logCount(t, log, "start") == 2 })
}

func TestStopDaemonDoesNotRestart(t *testing.T) {
	m, log := logManager(t, pidScript)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "start", func() bool { return logCount(t, log, "start") == 1 })
	time.Sleep(100 * time.Millisecond)
	m.StopDaemon()
	waitUntil(t, "stop", func() bool { return logCount(t, log, "stop") == 1 })
	select {
	case err := <-m.RestartFailErrorChannel:
		t.Fatalf("a deliberate stop was reported: %v", err)
	case <-time.After(500 * time.Millisecond):
	}
	if n := logCount(t, log, "start"); n != 1 {
		t.Fatalf("started %d times", n)
	}
}

// The old process exits late, after the new one is already up. That exit must
// not read as a crash of the new one.
func TestRestartOfSlowExitingProcessLeavesOneRunning(t *testing.T) {
	slow := `echo start >> "$LOG"; trap 'sleep 0.5; echo stop >> "$LOG"; exit 0' TERM INT; while :; do sleep 0.05; done`
	m, log := logManager(t, slow)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "start", func() bool { return logCount(t, log, "start") == 1 })
	time.Sleep(100 * time.Millisecond)
	for i := range 3 {
		if err := m.RestartDaemon(); err != nil {
			t.Fatal(err)
		}
		// the old one had exited before the new one started
		waitUntil(t, "new start", func() bool { return logCount(t, log, "start") == i+2 })
		if stops := logCount(t, log, "stop"); stops != i+1 {
			t.Fatalf("stops=%d after restart %d", stops, i+1)
		}
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(time.Second)
	if starts, stops := logCount(t, log, "start"), logCount(t, log, "stop"); starts != 4 || stops != 3 {
		t.Fatalf("starts=%d stops=%d, want 4 and 3", starts, stops)
	}
	mu.Lock()
	n := m.restartCount
	mu.Unlock()
	if n != 0 {
		t.Fatalf("restart budget used: %d", n)
	}
	select {
	case err := <-m.RestartFailErrorChannel:
		t.Fatalf("unexpected failure: %v", err)
	default:
	}
}

// The app quits while the watcher is restarting a daemon that exited by
// itself: at the exit, or after the old process is gone, just before the new
// one starts. No process may outlive StopDaemon.
func TestStopDaemonDuringAutomaticRestartStartsNothing(t *testing.T) {
	for _, stage := range []string{"after exit", "before start"} {
		t.Run(stage, func(t *testing.T) {
			m, log := logManager(t, `echo start >> "$LOG"; sleep 0.1; exit 1`)
			hit := make(chan struct{}, 1)
			autoRestartHook = func(s string) {
				if s == stage {
					m.StopDaemon()
					hit <- struct{}{}
				}
			}
			t.Cleanup(func() { autoRestartHook = nil })
			if err := m.StartDaemon(); err != nil {
				t.Fatal(err)
			}
			select {
			case <-hit:
			case <-time.After(waitFor):
				t.Fatal("watcher never reached " + stage)
			}
			time.Sleep(500 * time.Millisecond)
			if n := logCount(t, log, "start"); n != 1 {
				t.Fatalf("started %d times, want 1", n)
			}
			select {
			case err := <-m.RestartFailErrorChannel:
				t.Fatalf("a deliberate stop was reported: %v", err)
			default:
			}
		})
	}
}

// StopDaemon lands while the watcher's new process is already up: that one is
// the one stopped.
func TestStopDaemonStopsAProcessStartedBeforeIt(t *testing.T) {
	m, log := logManager(t, `echo start >> "$LOG"; trap 'echo stop >> "$LOG"; exit 0' TERM INT; if [ "$(grep -c start "$LOG")" = 1 ]; then sleep 0.1; exit 1; fi; while :; do sleep 0.05; done`)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "restart", func() bool { return logCount(t, log, "start") == 2 })
	time.Sleep(100 * time.Millisecond)
	m.StopDaemon()
	waitUntil(t, "stop", func() bool { return logCount(t, log, "stop") == 1 })
}

// Retry on the crash screen works after the automatic restarts gave up.
func TestRetryStartsAfterTheLimitIsBreached(t *testing.T) {
	m, log := logManager(t, `echo start >> "$LOG"; exit 1`)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-m.RestartFailErrorChannel:
	case <-time.After(waitFor):
		t.Fatal("no restart failure reported")
	}
	before := logCount(t, log, "start")
	if err := m.Retry(); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "start after Retry", func() bool { return logCount(t, log, "start") > before })
}

// The app quits while the crash screen's restart is running: it must not
// leave a daemon behind.
func TestStopDaemonDuringManualRestartStartsNothing(t *testing.T) {
	m, log := logManager(t, `echo start >> "$LOG"; while :; do sleep 0.05; done`)
	if err := m.StartDaemon(); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "start", func() bool { return logCount(t, log, "start") == 1 })
	autoRestartHook = func(s string) {
		if s == "before start" {
			m.StopDaemon()
		}
	}
	t.Cleanup(func() { autoRestartHook = nil })
	if err := m.RestartDaemon(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if n := logCount(t, log, "start"); n != 1 {
		t.Fatalf("started %d times, want 1", n)
	}
}
