package main

import (
	"github.com/urfave/cli/v3"
)

var (
	commands = &cli.Command{
		Name:    appname,
		Usage:   "OpenResearch Vault Exporter",
		Version: version,
		Commands: []*cli.Command{
			{
				Name:   "import",
				Usage:  "import secrets into Vault",
				Before: prepare,
				Action: run,
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:     "force-overwrite",
						Aliases:  []string{"f"},
						Usage:    "force overwrites existing secrets",
						Value:    false,
						Required: false,
					},
				},
			},
			{
				Name:   "export",
				Usage:  "export secrets from Vault",
				Before: prepare,
				Action: run,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "mountpath",
						Aliases:  []string{"m"},
						Usage:    "vault mountpath to export (default exports all mounts)",
						Value:    "all",
						Required: false,
					},
				},
			},
			{
				Name:   "backup",
				Usage:  "export and upload secrets to s3 bucket",
				Before: prepare,
				Action: run,
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:     "daemon",
						Aliases:  []string{"d"},
						Usage:    "start in daemon mode",
						Value:    false,
						Required: false,
					},
					&cli.IntFlag{
						Name:     "interval",
						Aliases:  []string{"i"},
						Usage:    "backup interval in hours",
						Value:    24,
						Required: false,
					},
					&cli.IntFlag{
						Name:     "retention",
						Aliases:  []string{"r"},
						Usage:    "backup retention (how long to keep the backup in days)",
						Value:    30,
						Required: false,
					},
					&cli.StringFlag{
						Name:     "mountpath",
						Aliases:  []string{"m"},
						Usage:    "vault mountpath to export (default exports all mounts)",
						Value:    "all",
						Required: false,
					},
					&cli.StringFlag{
						Name:     "endpoint",
						Aliases:  []string{"e"},
						Usage:    "s3 endpoint",
						Required: false,
						Sources:  cli.EnvVars("S3_ENDPOINT"),
					},
					&cli.StringFlag{
						Name:     "location",
						Aliases:  []string{"l"},
						Usage:    "s3 bucket location",
						Required: false,
						Sources:  cli.EnvVars("S3_LOCATION"),
					},
					&cli.StringFlag{
						Name:     "bucket",
						Aliases:  []string{"b"},
						Usage:    "s3 bucket",
						Required: false,
						Sources:  cli.EnvVars("S3_BUCKET_NAME"),
					},
				},
			},
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "exportdir",
				Aliases:  []string{"e"},
				Usage:    "export directory to store files (created if it does not exist)",
				Value:    "export",
				Required: false,
			},
			&cli.StringFlag{
				Name:     "age-private-key",
				Usage:    "AGE encryption private key",
				Sources:  cli.EnvVars("AGE_PRIVATE_KEY"),
				Required: false,
			},
			&cli.BoolFlag{
				Name:     "insecure",
				Usage:    "skip tls verification for vault endpoint",
				Value:    false,
				Required: false,
			},
			&cli.StringFlag{
				Name:     "log-level",
				Usage:    "logging level to use",
				Value:    "info",
				Aliases:  []string{"l"},
				Sources:  cli.EnvVars("LOG_LEVEL"),
				Required: false,
			},
			&cli.BoolFlag{
				Name:     "dry-run",
				Usage:    "run in dry-run mode (just lists what would be exported)",
				Required: false,
				Value:    false,
			},
		},
	}
)
