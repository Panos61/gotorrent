package main

import (
	"context"
	"fmt"
	"gotorrent/internal/config"
	"gotorrent/internal/engine"
	"gotorrent/internal/tui"
	"os"
	"os/signal"

	tea "charm.land/bubbletea/v2"
)

const logPath = "debug.log"

func main() {
	// cmd.Execute()
	if err := run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg, err := config.Load("config.toml")
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	logFile, err := tea.LogToFile(logPath, "debug")
	if err != nil {
		return fmt.Errorf("fatal: %w", err)
	}
	defer func() {
		logFile.Close()
		os.Remove(logPath)
	}()

	p := tea.NewProgram(tui.InitialModel(ctx, cfg, engine.NewTransfer()))
	_, err = p.Run()
	return err
}
