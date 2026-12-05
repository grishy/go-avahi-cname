package cmd

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/miekg/dns"
	"github.com/urfave/cli/v3"

	"github.com/grishy/go-avahi-cname/v3/internal/avahi"
)

// Cname returns the command that publishes CNAME records for the given names.
func Cname() *cli.Command {
	return &cli.Command{
		Name:      "cname",
		Usage:     "Publish CNAME records for the given names",
		ArgsUsage: "NAME...",
		Flags: []cli.Flag{
			ttlFlag(),
			&cli.Uint32Flag{
				Name:      "interval",
				Value:     300,
				Sources:   cli.EnvVars("INTERVAL"),
				Usage:     "time in seconds between updates of the records in Avahi",
				Validator: positive,
			},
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

	fqdn := c.String("fqdn")
	if fqdn == "" {
		fqdn = publisher.Fqdn()
	}
	cnames := fullNames(fqdn, c.Args().Slice())
	ttl := c.Uint32("ttl")
	interval := time.Duration(c.Uint32("interval")) * time.Second
	ctx = publisher.Watch(ctx)
	slog.Info("publishing CNAMEs", "cnames", cnames, "target", publisher.Fqdn(), "ttl", ttl, "interval", interval)

	// The first call registers the records. Each next call updates them.
	// An error or an Avahi change stops the command.
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err = publisher.PublishCNAMES(cnames, ttl); err != nil {
			return err
		}

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return avahi.ChangeErr(ctx)
		}
	}
}

// fullNames adds the domain to each name that is not fully qualified.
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
