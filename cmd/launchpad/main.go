package main

import (
	"log/slog"
	"os"
	"self-host-launchpad/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		slog.Error("launchpad stopped", "error", err)
		os.Exit(1)
	}
}
