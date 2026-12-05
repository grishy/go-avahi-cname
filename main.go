package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/lmittmann/tint"
	"github.com/urfave/cli/v3"

	"github.com/grishy/go-avahi-cname/v3/internal/cmd"
)

const (
	forceExitTimeout = 5 * time.Second
	appName          = "go-avahi-cname"
)

// version is set at build time with -ldflags "-X main.version=...".
// Builds without .git (Docker, Nix) need it. Other builds get it from Go.
var version string

func main() {
	os.Exit(runMain())
}

func runMain() int {
	ctx, _ := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	go handleGracefulShutdown(ctx)

	if err := run(ctx); err != nil {
		fmt.Println("Error:")
		fmt.Printf(" > %+v\n", err)
		return 1
	}

	// To avoid graceful shutdown timeout
	return 0
}

// run starts and configures the CLI application.
func run(ctx context.Context) error {
	return newCommand().Run(ctx, os.Args)
}

func newCommand() *cli.Command {
	return &cli.Command{
		Name:    appName,
		Usage:   "Create local domain names using Avahi daemon",
		Version: appVersion(),
		Description: `A tool that helps you create local domain names for your computer by using the Avahi daemon.

It works in two ways:
1. Automatic mode (use 'subdomain' command):
   Any subdomain you try to use (like myapp.computer.local) will automatically point to your computer

2. Manual mode (use 'cname' command):
   You can create your own domain names that point to your computer and keep them active

Need help? Visit https://github.com/grishy/go-avahi-cname`,
		Authors: []any{"Sergei G. <mail@grishy.dev>"},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "debug",
				Aliases: []string{"d"},
				Usage:   "enable debug logging",
				Sources: cli.EnvVars("DEBUG"),
				Value:   false,
			},
		},
		Before: setupLogger,
		Commands: []*cli.Command{
			cmd.Cname(),
			cmd.Subdomain(),
		},
	}
}

// handleGracefulShutdown manages graceful shutdown with timeout.
func handleGracefulShutdown(ctx context.Context) {
	<-ctx.Done()
	slog.Info("initiating graceful shutdown...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), forceExitTimeout)

	// Wait for cleanup or timeout
	<-shutdownCtx.Done()
	cancel() // To make linter happy

	if shutdownCtx.Err() == context.DeadlineExceeded {
		slog.Error("failed to shutdown gracefully, forcing exit")
		os.Exit(1)
	}
}

// setupLogger configures the global structured logger with appropriate settings.
func setupLogger(ctx context.Context, c *cli.Command) (context.Context, error) {
	w := os.Stdout
	level := slog.LevelInfo
	if c.Bool("debug") {
		level = slog.LevelDebug
	}

	slog.SetDefault(slog.New(
		tint.NewTextHandler(w, &tint.Options{
			Level:      level,
			NoColor:    !isTerminal(w),
			TimeFormat: time.TimeOnly,
		}),
	))

	return ctx, nil
}

// isTerminal reports whether f is a character device, such as a terminal.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// appVersion returns the version from the linker flag or from the Go build information.
func appVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "(devel)"
}
