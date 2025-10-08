package main

import (
	"context"
	"os"
	"runtime"
	"time"

	"github.com/openresearch/vault-exporter-importer/internal/backup"
	"github.com/openresearch/vault-exporter-importer/internal/crypto"
	"github.com/openresearch/vault-exporter-importer/internal/kvstore"
	"github.com/openresearch/vault-exporter-importer/internal/s3"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v3"
)

func run(ctx context.Context, cmd *cli.Command) error {

	exportdir := cmd.String("exportdir")
	mountpath := cmd.String("mountpath")
	daemon := cmd.Bool("daemon")
	endpoint := cmd.String("endpoint")
	bucket := cmd.String("bucket")
	location := cmd.String("location")
	force := cmd.Bool("force-overwrite")
	dryrun := cmd.Bool("dry-run")
	insecure := cmd.Bool("insecure")
	interval := cmd.Int("interval")
	retention := cmd.Int("retention")

	// create working directory
	// we quit if the directory already exists
	if err := os.MkdirAll(exportdir, 0750); err != nil {
		log.Error().Err(err).Msg("could not create export directory")
	}

	// create new age instance
	a, err := crypto.New(exportdir)
	if err != nil {
		return err
	}

	// create vault kvstore client
	v, err := kvstore.New(insecure)
	if err != nil {
		return err
	}

	switch cmd.Name {
	case "import":
		if err := backup.Import(ctx, a, v, exportdir, force, dryrun); err != nil {
			return err
		}
	case "export":
		if err := backup.Export(ctx, a, v, exportdir, mountpath); err != nil {
			return err
		}
	case "backup":

		// create new minio instance
		m, err := s3.New(ctx, endpoint, bucket, location)
		if err != nil {
			return err
		}

		if err := runBackup(ctx, a, v, m, exportdir, mountpath, bucket, daemon, interval, retention); err != nil {
			return err
		}

	}

	return nil
}

// runBackup is the entry point for the backup operations
func runBackup(ctx context.Context, a *crypto.Age, v *kvstore.Vault, m *s3.Minio, edir, mp, bucket string, daemon bool, interval, retention int64) error {

	b := backup.New(a, v, m, edir, mp, bucket, retention)

	if daemon {
		log.Info().Msgf("started %s %s (%s), built %s, %s", appname, version, commit, date, runtime.Version())

		// create initial backup
		if err := b.Run(ctx); err != nil {
			return err
		}

		intervalDuration := time.Duration(interval) * time.Hour
		ticker := time.NewTicker(intervalDuration)
		defer ticker.Stop()

		vTicker := time.NewTicker(1 * time.Hour)
		defer vTicker.Stop()

		for {
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
				log.Debug().Msgf("backing up vault k/v stores")
				if err := b.Run(ctx); err != nil {
					log.Error().Err(err).Msg("backup run")
				}
				log.Info().Msgf("next backup run at %s", time.Now().Add(intervalDuration).Format(time.RFC3339))
			case <-vTicker.C:
				log.Debug().Msgf("renewing vault token")
				if err := b.Vault.RenewToken(); err != nil {
					log.Error().Err(err).Msg("renew vault token")
				}
			}
		}
	} else {
		if err := b.Run(ctx); err != nil {
			return err
		}
	}

	return nil
}

// prepare sets up the runtime
func prepare(ctx context.Context, cmd *cli.Command) (context.Context, error) {

	// configure logging
	log_level := cmd.String("log-level")

	switch log_level {
	case "TRACE", "trace":
		zerolog.SetGlobalLevel(zerolog.TraceLevel)
	case "DEBUG", "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "ERROR", "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	case "INFO", "info":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})

	return ctx, nil
}
