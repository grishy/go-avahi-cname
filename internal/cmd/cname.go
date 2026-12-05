package cmd

import (
	"cmp"
	"context"
	"errors"
	"log/slog"

	"github.com/miekg/dns"
	"github.com/urfave/cli/v3"

	"github.com/grishy/go-avahi-cname/v3/internal/avahi"
)

func Cname() *cli.Command {
	return &cli.Command{
		Name:      "cname",
		Usage:     "Publish CNAME records for the given names",
		ArgsUsage: "NAME...",
		Flags: []cli.Flag{
			ttlFlag(),
			// v2 used --interval. Accept it, so that old commands still start.
			&cli.Uint32Flag{Name: "interval", Sources: cli.EnvVars("INTERVAL"), Hidden: true},
			fqdnFlag("domain to add to each name that does not end with a dot"),
		},
		Action: runCname,
	}
}

func runCname(ctx context.Context, c *cli.Command) error {
	if c.NArg() == 0 {
		return errors.New("give one or more names")
	}

	publisher, err := avahi.NewPublisher()
	if err != nil {
		return err
	}
	defer publisher.Close()

	cnames := fullNames(cmp.Or(c.String("fqdn"), publisher.FQDN()), c.Args().Slice())
	ttl := c.Uint32("ttl")
	if c.IsSet("interval") {
		slog.Warn("--interval and INTERVAL have no effect since v3")
	}

	ctx = publisher.Watch(ctx)
	for _, cname := range cnames {
		if err = publisher.PublishCNAME(cname, ttl); err != nil {
			return err
		}
	}
	slog.Info("published CNAMEs", "cnames", cnames, "target", publisher.FQDN(), "ttl", ttl)

	// Avahi keeps the records until the connection closes.
	<-ctx.Done()
	return avahi.WatchErr(ctx)
}

func fullNames(domain string, names []string) []string {
	result := make([]string, len(names))
	for i, name := range names {
		if dns.IsFqdn(name) {
			result[i] = name
		} else {
			result[i] = dns.Fqdn(name + "." + domain)
		}
	}
	return result
}
