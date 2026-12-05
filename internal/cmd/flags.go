package cmd

import (
	"errors"

	"github.com/urfave/cli/v3"
)

func positive(value uint32) error {
	if value == 0 {
		return errors.New("value must be greater than 0")
	}
	return nil
}

func ttlFlag() cli.Flag {
	return &cli.Uint32Flag{
		Name:      "ttl",
		Value:     600,
		Sources:   cli.EnvVars("TTL"),
		Usage:     "time in seconds that clients can keep the CNAME record in cache",
		Validator: positive,
	}
}

func fqdnFlag(usage string) cli.Flag {
	return &cli.StringFlag{
		Name:        "fqdn",
		Sources:     cli.EnvVars("FQDN"),
		Usage:       usage,
		DefaultText: "host name from Avahi, <hostname>.local.",
	}
}
