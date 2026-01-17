package monitor

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/onoja123/gomon/internal/config"
	"github.com/onoja123/gomon/internal/logger"
	"github.com/onoja123/gomon/internal/runner"
)

type Monitor struct {
	cfg       *config.Config
	watcher   *fsnotify.Watcher
	runner    *runner.Runner
	logger    *logger.Logger
	debounce  *time.Timer
	restartCh chan bool
	stdinCh   chan string
	mu        sync.Mutex
}

func NewMonitor(cfg *config.Config, runner *runner.Runner) (*Monitor, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	m := &Monitor{
		cfg:       cfg,
		watcher:   watcher,
		runner:    runner,
		logger:    logger.New(cfg.NoColors, cfg.Verbose),
		restartCh: make(chan bool, 1),
		stdinCh:   make(chan string, 1),
	}

	if err := m.addWatchRecursive(cfg.WatchDir); err != nil {
		return nil, err
	}

	return m, nil
}

func (m *Monitor) Start() error {
	m.logger.Info("Starting gomon...")
	m.logger.Success("Watching: %s", m.cfg.WatchDir)

	// Run initial commands
	go m.runner.RunAll()

	// Watch stdin for manual restart
	go m.watchStdin()

	// Watch file changes
	go m.watchFiles()

	return nil
}

func (m *Monitor) Close() {
	if m.debounce != nil {
		m.debounce.Stop()
	}
	m.runner.Stop()
	m.watcher.Close()
}

func (m *Monitor) addWatchRecursive(root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			if m.shouldIgnore(path) {
				return filepath.SkipDir
			}
			if err := m.watcher.Add(path); err != nil {
				return err
			}
			m.logger.Debug("Watching: %s", path)
		}
		return nil
	})
}

func (m *Monitor) shouldIgnore(path string) bool {
	base := filepath.Base(path)
	for _, pattern := range m.cfg.Ignore {
		matched, _ := filepath.Match(pattern, base)
		if matched || strings.Contains(path, pattern) {
			return true
		}
	}
	return false
}

func (m *Monitor) shouldWatch(path string) bool {
	if m.shouldIgnore(path) {
		return false
	}

	ext := filepath.Ext(path)
	for _, e := range m.cfg.Extensions {
		if ext == e {
			return true
		}
	}
	return false
}

func (m *Monitor) watchStdin() {
	reader := bufio.NewReader(os.Stdin)
	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return
			}
			continue
		}
		m.stdinCh <- input
	}
}

func (m *Monitor) watchFiles() {
	for {
		select {
		case event, ok := <-m.watcher.Events:
			if !ok {
				return
			}

			if m.shouldWatch(event.Name) {
				if event.Op&fsnotify.Write == fsnotify.Write ||
					event.Op&fsnotify.Create == fsnotify.Create {

					m.logger.Debug("File changed: %s", event.Name)

					if m.debounce != nil {
						m.debounce.Stop()
					}
					m.debounce = time.AfterFunc(m.cfg.Delay, func() {
						m.logger.Info("Restarting due to changes...")
						m.runner.RunAll()
					})
				}
			}

		case input := <-m.stdinCh:
			if strings.TrimSpace(input) == "rs" {
				m.logger.Info("Manually restarting...")
				m.runner.RunAll()
			}

		case err, ok := <-m.watcher.Errors:
			if !ok {
				return
			}
			m.logger.Error("Watcher error: %v", err)
		}
	}
}
