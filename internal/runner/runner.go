package runner

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"

	"github.com/onoja123/gomon/internal/config"
	"github.com/onoja123/gomon/internal/logger"
)

type Runner struct {
	cfg    *config.Config
	logger *logger.Logger
	cmd    *exec.Cmd
	mu     sync.Mutex
}

func NewRunner(cfg *config.Config) *Runner {
	return &Runner{
		cfg:    cfg,
		logger: logger.New(cfg.NoColors, cfg.Verbose),
	}
}

func (r *Runner) RunAll() {
	r.Stop()

	// Execute queue commands in order
	if len(r.cfg.Queue) > 0 {
		for _, q := range r.cfg.Queue {
			r.logger.Info("Running queue: %s", q.Name)
			if err := r.runCommand(q.Command); err != nil {
				r.logger.Error("Queue '%s' failed: %v", q.Name, err)
				return
			}
		}
	}

	// Execute standard actions
	if r.cfg.Format {
		r.logger.Info("Formatting...")
		if err := r.runCommand([]string{"go", "fmt", r.cfg.WatchDir + "/..."}); err != nil {
			r.logger.Error("Format failed: %v", err)
			return
		}
	}

	if r.cfg.Build {
		r.logger.Info("Building...")
		args := []string{"go", "build"}
		if r.cfg.Verbose {
			args = append(args, "-x")
		}
		args = append(args, r.cfg.WatchDir+"/...")
		if err := r.runCommand(args); err != nil {
			r.logger.Error("Build failed: %v", err)
			return
		}
	}

	if r.cfg.Test {
		r.logger.Info("Testing...")
		args := []string{"go", "test"}
		if r.cfg.Verbose {
			args = append(args, "-v")
		}
		args = append(args, r.cfg.WatchDir+"/...")
		if err := r.runCommand(args); err != nil {
			r.logger.Error("Test failed: %v", err)
			return
		}
	}

	if r.cfg.Install {
		r.logger.Info("Installing...")
		args := []string{"go", "install"}
		if r.cfg.Verbose {
			args = append(args, "-x")
		}
		args = append(args, r.cfg.WatchDir+"/...")
		if err := r.runCommand(args); err != nil {
			r.logger.Error("Install failed: %v", err)
			return
		}
	}

	// Run custom command
	if len(r.cfg.Command) > 0 {
		r.logger.Info("Running custom command: %v", r.cfg.Command)
		r.runLongCommand(r.cfg.Command)
	}
}

func (r *Runner) runCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("empty command")
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = r.cfg.WatchDir

	return cmd.Run()
}

func (r *Runner) runLongCommand(args []string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(args) == 0 {
		return
	}

	r.cmd = exec.Command(args[0], args[1:]...)
	r.cmd.Stdout = os.Stdout
	r.cmd.Stderr = os.Stderr
	r.cmd.Stdin = os.Stdin
	r.cmd.Dir = r.cfg.WatchDir
	r.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := r.cmd.Start(); err != nil {
		r.logger.Error("Failed to start command: %v", err)
		return
	}

	go func() {
		err := r.cmd.Wait()
		if err != nil {
			r.logger.Error("Command exited with error: %v", err)
		} else {
			r.logger.Info("Command exited cleanly")
		}
	}()
}

func (r *Runner) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cmd == nil || r.cmd.Process == nil {
		return
	}

	pgid, err := syscall.Getpgid(r.cmd.Process.Pid)
	if err == nil {
		syscall.Kill(-pgid, syscall.SIGTERM)
	}

	r.cmd.Process.Signal(syscall.SIGTERM)
	r.cmd = nil
}
