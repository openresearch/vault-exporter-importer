package backup

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/openresearch/vault-exporter-importer/internal/crypto"
	"github.com/openresearch/vault-exporter-importer/internal/kvstore"
	"github.com/openresearch/vault-exporter-importer/internal/s3"
	"github.com/rs/zerolog/log"
)

type Backup struct {
	Exportdir string
	Mountpath string
	Endpoint  string
	Bucket    string
	Location  string
	Age       *crypto.Age
	Vault     *kvstore.Vault
	Minio     *s3.Minio
	Retention int64
}

func New(a *crypto.Age, vault *kvstore.Vault, m *s3.Minio, exportdir, mountpath, bucket string, retention int64) *Backup {

	// TOOD: fix missing parameters (for minio)
	return &Backup{
		Exportdir: exportdir,
		Mountpath: mountpath,
		Age:       a,
		Vault:     vault,
		Minio:     m,
		Bucket:    bucket,
		Retention: retention,
	}
}

// backup uploads all files from `exportdir` to the provided s3 object store
// and removes them from the filesystem
func (b *Backup) Run(ctx context.Context) error {

	// export secrets to filesystem
	if err := Export(ctx, b.Age, b.Vault, b.Exportdir, b.Mountpath); err != nil {
		return err
	}

	// decrypt and import secrets
	files, err := readDirRecursive(b.Exportdir)
	if err != nil {
		return err
	}

	// we creation and expiration timestamp for retention purposes
	timenow := time.Now()
	timestamp := strconv.FormatInt(timenow.Unix(), 10)
	expires := timenow.Add(time.Duration(b.Retention*24) * time.Hour)

	for _, f := range files {
		log.Debug().Msgf("uploading file %s to %s%s", f, b.Endpoint, b.Bucket)

		if err := b.Minio.Upload(ctx, expires, timestamp, f); err != nil {
			log.Error().Err(err).Msg("upload object")
			continue
		}

		// remove uploaded file
		if err := os.Remove(f); err != nil {
			log.Error().Err(err).Msg("remove object")
			continue
		}
	}

	// cleanup expired objects
	if err := b.Minio.Cleanup(ctx); err != nil {
		return err
	}
	log.Debug().Msgf("cleanup on S3 bucket %s done", b.Bucket)

	log.Info().Msgf("uploading encrypted Vault secrets to S3 bucket %s done", b.Bucket)

	return nil
}
