package daemon

import (
	"context"
	"fmt"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"os"
	"sync"
)

// mu guards daemonProcess, restartOnFailure and restartCount of every
// DaemonManager (there is one per process; the type is copied by value, so the
// lock can't live in it). Never hold it across a signal, a restart or a
// channel send.
var mu sync.Mutex

type DaemonManager struct {
	daemonProcess           DaemonProcess
	cmd                     []string
	restartOnFailure        bool
	restartCount            int
	daemonErrorChannel      chan error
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
		restartOnFailure:        true,
		daemonErrorChannel:      make(chan error, 1),
		RestartFailErrorChannel: make(chan error, 1),
	}, nil
}

func (d *DaemonManager) StartDaemon() error {
	logger.Log.Info().Msg("starting daemon")
	mu.Lock()
	d.restartOnFailure = true
	proc := d.daemonProcess
	mu.Unlock()
	err := proc.StartDaemon()
	if err != nil {
		return err
	}
	go proc.MonitorDaemon(d.daemonErrorChannel)
	go d.listenForErrors()
	return nil
}

func (d *DaemonManager) RestartDaemon() error {
	d.StopDaemon()
	daemon, err := NewDaemonProcess(context.Background(), d.cmd)
	mu.Lock()
	d.daemonProcess = daemon
	mu.Unlock()
	if err != nil {
		return err
	}
	return d.StartDaemon()
}

func (d *DaemonManager) StopDaemon() {
	mu.Lock()
	d.restartOnFailure = false
	proc := d.daemonProcess
	mu.Unlock()
	if proc.cmd == nil || proc.cmd.Process == nil {
		return
	}
	err := proc.cmd.Process.Signal(os.Interrupt)
	if err != nil {
		d.forceKill(proc)
	}
}

func (d *DaemonManager) listenForErrors() {
	err := <-d.daemonErrorChannel
	logger.Log.Error().Err(err).Msg("daemon error")
	mu.Lock()
	if !d.restartOnFailure {
		mu.Unlock()
		return
	}
	if d.restartCount >= 3 {
		mu.Unlock()
		d.reportRestartFailure(fmt.Errorf("max daemon retry breached: %w", err))
		return
	}
	d.restartCount++
	mu.Unlock()
	err = d.RestartDaemon()
	if err != nil {
		d.reportRestartFailure(fmt.Errorf("failed to restart daemon: %w", err))
		return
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
