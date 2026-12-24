package daemon

import (
	"context"
	"fmt"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"os"
	"sync"
	"time"
)

// stopTimeout is how long RestartDaemon waits for the old process to exit
// before killing it, so the new one can bind the port.
const stopTimeout = 5 * time.Second

// mu guards daemonProcess and restartCount of every
// DaemonManager (there is one per process; the type is copied by value, so the
// lock can't live in it). Never hold it across a signal, a restart or a
// channel send.
var mu sync.Mutex

type DaemonManager struct {
	daemonProcess           DaemonProcess
	cmd                     []string
	restartCount            int
	RestartFailErrorChannel chan error
}

func NewDaemonManager(cmd []string) (DaemonManager, error) {
	daemon, err := NewDaemonProcess(context.Background(), cmd)
	if err != nil {
		return DaemonManager{}, err
	}
	return DaemonManager{
		daemonProcess:           daemon,
		cmd:                     cmd,
		RestartFailErrorChannel: make(chan error, 1),
	}, nil
}

func (d *DaemonManager) StartDaemon() error {
	logger.Log.Info().Msg("starting daemon")
	mu.Lock()
	proc := d.daemonProcess
	mu.Unlock()
	if err := proc.StartDaemon(); err != nil {
		return err
	}
	go d.watch(proc)
	return nil
}

// watch handles the exit of one process. A stop the app asked for is ignored;
// any other exit counts as a crash. Each process has its own watcher, so a late
// exit of an old process never reads as one of the new.
func (d *DaemonManager) watch(proc DaemonProcess) {
	exits := make(chan error, 1)
	proc.MonitorDaemon(exits)
	select {
	case err := <-exits:
		d.handleExit(err)
	default:
	}
}

// RestartDaemon stops the current process, waits for it to exit so the port is
// free, then starts a new one.
func (d *DaemonManager) RestartDaemon() error {
	old := d.stop()
	if old.running() {
		select {
		case <-old.done:
		case <-time.After(stopTimeout):
			d.forceKill(old)
			<-old.done
		}
	}
	daemon, err := NewDaemonProcess(context.Background(), d.cmd)
	if err != nil {
		return err
	}
	mu.Lock()
	d.daemonProcess = daemon
	mu.Unlock()
	return d.StartDaemon()
}

func (d *DaemonManager) StopDaemon() { d.stop() }

// stop marks the current process as stopped on purpose and signals it.
func (d *DaemonManager) stop() DaemonProcess {
	mu.Lock()
	proc := d.daemonProcess
	mu.Unlock()
	if proc.stopping == nil {
		return proc
	}
	proc.markStopping()
	if !proc.running() {
		return proc
	}
	if err := proc.cmd.Process.Signal(os.Interrupt); err != nil {
		d.forceKill(proc)
	}
	return proc
}

func (d *DaemonManager) handleExit(err error) {
	logger.Log.Error().Err(err).Msg("daemon error")
	mu.Lock()
	if d.restartCount >= 3 {
		mu.Unlock()
		d.reportRestartFailure(fmt.Errorf("max daemon retry breached: %w", err))
		return
	}
	d.restartCount++
	mu.Unlock()
	if err := d.RestartDaemon(); err != nil {
		d.reportRestartFailure(fmt.Errorf("failed to restart daemon: %w", err))
	}
}

func (d *DaemonManager) reportRestartFailure(err error) {
	select {
	case d.RestartFailErrorChannel <- err:
	default:
	}
}

func (d *DaemonManager) forceKill(proc DaemonProcess) {
	logger.Log.Warn().Msg("force killing process")
	if err := proc.cmd.Process.Kill(); err != nil {
		logger.Log.Error().Err(err).Msg("failed to kill process")
	}
	if proc.cancel != nil {
		proc.cancel()
	}
}

// StderrTail returns the daemon's last TailLines stderr lines.
func (d *DaemonManager) StderrTail() []string {
	mu.Lock()
	stderr := d.daemonProcess.stderr
	mu.Unlock()
	if stderr == nil {
		return nil
	}
	return stderr.lines(TailLines)
}

// Retry restarts the daemon on the user's request and gives it a fresh
// automatic-restart budget.
func (d *DaemonManager) Retry() error {
	mu.Lock()
	d.restartCount = 0
	mu.Unlock()
	return d.RestartDaemon()
}
