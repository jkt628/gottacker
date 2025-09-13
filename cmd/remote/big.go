//go:build !tinygo

package main

import (
	"flag"
	"log/slog"
	"os"
)

var logger *slog.Logger

func post() {
	logLevel := slog.LevelInfo
	flag.StringVar(&serverAddr, "server", serverAddr, "Server address")
	flag.StringVar(&serverAddr, "s", serverAddr, "Server address")
	flag.StringVar(&defaultAdapter, "adapter", defaultAdapter, "Bluetooth adapter")
	flag.StringVar(&defaultAdapter, "i", defaultAdapter, "Bluetooth adapter")
	flag.BoolFunc("debug", "Enable debug logging", func(s string) error {
		logLevel = slog.LevelDebug
		return nil
	})
	flag.Parse()

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})
	logger = slog.New(handler)
}
