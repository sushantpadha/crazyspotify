package cli

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/buildinfo"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	fn()
	os.Stdout = old
	_ = w.Close()
	return <-done
}

func TestRunUnknownCommandPrintsUsage(t *testing.T) {
	out := captureStdout(t, func() { Run([]string{"bogus"}) })
	for _, want := range []string{"Usage: crazyspotify", "doctor", "cache", "version"} {
		if !strings.Contains(out, want) {
			t.Errorf("usage missing %q:\n%s", want, out)
		}
	}
}

func TestRunVersionPrintsBuildInfo(t *testing.T) {
	out := captureStdout(t, func() { Run([]string{"version"}) })
	if out != buildinfo.Text() {
		t.Fatalf("got %q want %q", out, buildinfo.Text())
	}
}

func TestVersionWithExtraArgsPrintsUsage(t *testing.T) {
	out := captureStdout(t, func() { Run([]string{"version", "x"}) })
	if !strings.Contains(out, "Usage:") {
		t.Fatalf("expected usage, got %q", out)
	}
}

func TestCacheRejectsOtherSubcommands(t *testing.T) {
	out := captureStdout(t, func() { Run([]string{"cache", "wipe"}) })
	if !strings.Contains(out, "Usage:") {
		t.Fatalf("expected usage, got %q", out)
	}
}

func TestCacheClearPrintsConfirmation(t *testing.T) {
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", t.TempDir())
	out := captureStdout(t, func() { Run([]string{"cache", "clear"}) })
	if strings.TrimSpace(out) != "Cache cleared" {
		t.Fatalf("got %q", out)
	}
}

func TestDoctorUnknownFlagPrintsUsage(t *testing.T) {
	out := captureStdout(t, func() { Run([]string{"doctor", "--bogus"}) })
	if !strings.Contains(out, "Usage:") {
		t.Fatalf("expected usage, got %q", out)
	}
}

// doctor exits the process, so run it in a child.
func TestDoctorExitsWithReportAndCode(t *testing.T) {
	if os.Getenv("CLI_TEST_DOCTOR") == "1" {
		Run([]string{"doctor", "--no-network"})
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestDoctorExitsWithReportAndCode$")
	cmd.Env = append(os.Environ(), "CLI_TEST_DOCTOR=1", "CRAZYSPOTIFY_STATE_DIR="+t.TempDir())
	out, err := cmd.CombinedOutput()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if strings.TrimSpace(s) == "" {
		t.Fatal("doctor printed nothing")
	}
	if code != 0 && code != 1 {
		t.Fatalf("unexpected exit code %d\n%s", code, s)
	}
}
