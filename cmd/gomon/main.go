package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/onoja123/gomon/internal/cli"
	"github.com/onoja123/gomon/internal/config"
	"github.com/onoja123/gomon/internal/monitor"
	"github.com/onoja123/gomon/internal/runner"
)

func main() {
	// Parse CLI flags and arguments
	opts := cli.ParseArgs()

	// Load configuration file if exists
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil && !os.IsNotExist(err) {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Merge CLI options with config file
	cfg = config.Merge(cfg, opts)

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Printf("Invalid configuration: %v\n", err)
		os.Exit(1)
	}

	// Create command runner
	cmdRunner := runner.NewRunner(cfg)

	// Create file monitor
	mon, err := monitor.NewMonitor(cfg, cmdRunner)
	if err != nil {
		fmt.Printf("Error creating monitor: %v\n", err)
		os.Exit(1)
	}
	defer mon.Close()

	// Handle OS signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Start monitoring
	if err := mon.Start(); err != nil {
		fmt.Printf("Error starting monitor: %v\n", err)
		os.Exit(1)
	}

	// Wait for interrupt
	<-sigCh
	fmt.Println("\n[gomon] Shutting down...")
}
