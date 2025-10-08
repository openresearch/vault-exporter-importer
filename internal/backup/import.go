package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/openresearch/vault-exporter-importer/internal/crypto"
	"github.com/openresearch/vault-exporter-importer/internal/kvstore"
	"github.com/rs/zerolog/log"
)

// runImport decrypts and imports all secrets to the provided vault instance
func Import(ctx context.Context, a *crypto.Age, vc *kvstore.Vault, exportdir string, force, dryrun bool) error {

	// we quit if the exportdir directory does not exists
	if _, err := os.Stat(exportdir); errors.Is(err, os.ErrNotExist) {
		log.Fatal().Msgf(
			"export directory '%s' does not exist. \nHint: use `-e $EXPORTDIR` to set a different one. (%s -h for help)",
			exportdir,
			"vault-exporter-importer",
		)
	}

	// decrypt and import secrets
	files, err := readDirRecursive(exportdir)
	if err != nil {
		return err
	}

	for _, f := range files {
		secretFile, err := a.Decrypt(f)
		if err != nil {
			return err
		}

		var secret kvstore.Secret
		if err := json.Unmarshal(secretFile, &secret); err != nil {
			return err
		}

		// dry-run skips file
		if dryrun {
			log.Debug().Msgf("importing secret %s%s, force: %t (dry-run)", secret.Mountpath, secret.Path, force)
			continue
		}

		log.Debug().Msgf("importing secret %s, force: %t", secret.Path, force)
		if err := vc.Import(ctx, secret, force); err != nil {
			return err
		}
	}

	log.Info().Msgf("importing secrets to Vault done")

	return nil
}

// readDirRecursive will return all encrypted secrets files
// from the secified path in `root`
func readDirRecursive(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			fmt.Printf("prevent panic by handling failure accessing a path %q: %v\n", path, err)
			return err
		}
		if !d.IsDir() {
			fileInfo, err := d.Info()
			if err != nil {
				return err
			}
			if strings.HasSuffix(fileInfo.Name(), ".json.age") {
				files = append(files, path)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return files, nil
}
