package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/miekg/dns"
	"github.com/urfave/cli/v3"

	"github.com/grishy/go-avahi-cname/v3/internal/avahi"
)

// maxMDNSMessageSize is from RFC 6762, section 17.
const maxMDNSMessageSize = 9000

func Subdomain() *cli.Command {
	return &cli.Command{
		Name:  "subdomain",
		Usage: "Publish a CNAME record for each queried subdomain",
		Flags: []cli.Flag{
			ttlFlag(),
			fqdnFlag("domain whose subdomains get CNAME records"),
		},
		Action: runSubdomain,
	}
}

func runSubdomain(ctx context.Context, c *cli.Command) error {
	publisher, err := avahi.NewDynamicPublisher()
	if err != nil {
		return err
	}
	defer publisher.Close()

	fqdn := c.String("fqdn")
	if fqdn == "" {
		fqdn = publisher.Fqdn()
	}
	ttl := c.Uint32("ttl")

	ctx, cancel := context.WithCancel(publisher.Watch(ctx))
	defer cancel()

	conn, err := listenMDNS(ctx)
	if err != nil {
		return err
	}
	// Close the socket when the context ends. This stops the blocked read.
	context.AfterFunc(ctx, func() { _ = conn.Close() })

	slog.Info("publishing CNAMEs for subdomains", "domain", fqdn, "target", publisher.Fqdn(), "ttl", ttl)

	buf := make([]byte, maxMDNSMessageSize)
	for {
		n, _, readErr := conn.ReadFromUDP(buf)
		if readErr != nil {
			if ctx.Err() != nil {
				return avahi.ChangeErr(ctx)
			}
			return fmt.Errorf("read mDNS packet: %w", readErr)
		}

		var msg dns.Msg
		if unpackErr := msg.Unpack(buf[:n]); unpackErr != nil {
			slog.Debug("skip packet that is not a valid DNS message", "error", unpackErr)
			continue
		}

		for _, name := range matchingQuestionNames(fqdn, msg.Question) {
			err = publisher.PublishCNAMES([]string{name}, ttl)
			if avahi.IsInvalidName(err) {
				// Names come from the network. Avahi refuses some of them,
				// for example a name with a space or with bytes that are not UTF-8.
				slog.Debug("skip name that Avahi refuses", "name", name, "error", err)
				continue
			}
			if err != nil {
				return err
			}
		}
	}
}

func matchingQuestionNames(fqdn string, questions []dns.Question) []string {
	suffix := strings.ToLower("." + dns.Fqdn(fqdn))
	names := make([]string, 0, len(questions))

	for _, question := range questions {
		if strings.HasSuffix(strings.ToLower(question.Name), suffix) {
			names = append(names, question.Name)
		}
	}

	return names
}
