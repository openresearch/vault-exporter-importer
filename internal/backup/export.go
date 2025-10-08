package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/openresearch/vault-exporter-importer/internal/crypto"
	"github.com/openresearch/vault-exporter-importer/internal/kvstore"
	"github.com/rs/zerolog/log"
)

// runExport fetches, ecrypts and writes vault secrets to filesystem
func Export(ctx context.Context, a *crypto.Age, vc *kvstore.Vault, exportDir, mountpath string) error {

	log.Debug().Msgf("exporting Vault secrets to %s", exportDir)

	// find all KV engine types
	// and retrive all secrets inside
	mounts, err := vc.Export(ctx, mountpath)
	if err != nil {
		return err
	}

	// encrypt and export all secrets to the filesystem
	for _, m := range mounts {
		log.Debug().Msgf("exporting secrets from %s KVv2 engine", m.Path)

		if err := os.MkdirAll(exportDir, 0750); err != nil {
			return err
		}
		for _, s := range m.Secrets {
			log.Debug().Msgf("exporting secret with path %s: %s", s.Path, s.UUID)

			sj, err := json.Marshal(s)
			if err != nil {
				return err
			}

			filePath := fmt.Sprintf("%s/%s.json.age", exportDir, s.UUID)
			if err := a.Encrypt(filePath, sj); err != nil {
				return err
			}
		}
	}
	log.Info().Msgf("successully exported secrets to %s", exportDir)

	return nil
}
