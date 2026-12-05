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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, func() {
		stop() // A second signal stops the program at once.
		slog.Info("shutting down")
		time.AfterFunc(forceExitTimeout, func() {
			slog.Error("shutdown takes too long, stopping now")
			os.Exit(1)
		})
	})

	if err := newCommand().Run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func newCommand() *cli.Command {
	root := &cli.Command{
		Name:    appName,
		Usage:   "Publish mDNS CNAME records for this host through Avahi",
		Version: appVersion(),
		Description: `All records point to the host name that Avahi uses, for example myhost.local.
Avahi must run on this host.

More information: https://github.com/grishy/go-avahi-cname`,
		Authors: []any{"Sergei G. <mail@grishy.dev>"},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "debug",
				Aliases: []string{"d"},
				Usage:   "enable debug logging",
				Sources: cli.EnvVars("DEBUG"),
			},
		},
		Before: setupLogger,
		Commands: []*cli.Command{
			cmd.Cname(),
			cmd.Subdomain(),
		},
	}

	// The cli library prints a usage error with the help. main prints it again.
	// Thus return the error only. Each command needs this: it is not inherited.
	for _, c := range append(root.Commands, root) {
		c.OnUsageError = func(_ context.Context, _ *cli.Command, err error, _ bool) error {
			return err
		}
	}
	return root
}

func setupLogger(ctx context.Context, c *cli.Command) (context.Context, error) {
	w := os.Stderr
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

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func appVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "(devel)"
}
