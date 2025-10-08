package kvstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/hashicorp/vault-client-go"
	"github.com/hashicorp/vault-client-go/schema"
	"github.com/rs/zerolog/log"
)

type Vault struct {
	Client *vault.Client
}

type Mount struct {
	Path    string            `json:"name"`
	Type    string            `json:"type"`
	UUID    string            `json:"uuid"`
	Secrets map[string]Secret `json:"secret"`
}

type Secret struct {
	Path      string                  `json:"path"`
	UUID      string                  `json:"uuid"`
	Secret    schema.KvV2ReadResponse `json:"secret"`
	Mountpath string                  `json:"mountpath"`
}

// New returns a new Vault client
func New(insecure bool) (*Vault, error) {

	// prepare a client with the given base address
	client, err := vault.New(
		vault.WithAddress(os.Getenv("VAULT_ADDR")),
		vault.WithRequestTimeout(30*time.Second),
		vault.WithTLS(vault.TLSConfiguration{InsecureSkipVerify: insecure}),
	)
	if err != nil {
		return nil, err
	}
	// authenticate with a root token (insecure)
	if err := client.SetToken(os.Getenv("VAULT_TOKEN")); err != nil {
		return nil, err
	}

	v := &Vault{
		Client: client,
	}

	return v, nil
}

// RenewToken will renew the current auth token by 24h
func (v *Vault) RenewToken() error {

	_, err := v.Client.Auth.TokenRenewSelf(
		context.Background(),
		schema.TokenRenewSelfRequest{
			Increment: "24h",
		},
	)
	if err != nil {
		return err
	}

	return nil
}

// Export returns all KVv2 secrets in a vault kvstore cluster
func (v *Vault) Export(ctx context.Context, mp string) (map[string]Mount, error) {

	mounts, err := v.getKVMounts(ctx, mp)
	if err != nil {
		return nil, err
	}

	for key, mount := range mounts {
		secrets := make(map[string]Secret)
		if err := v.exportSecrets(ctx, secrets, "", mount.Path, 0); err != nil {
			return nil, err
		}
		mount.Secrets = secrets
		mounts[key] = mount
	}

	return mounts, nil
}

// Import writes the secret to the Vault secrets engine
// if it does not exist. If the secret at the specified path
// already exists, the write is not executed
func (v *Vault) Import(ctx context.Context, s Secret, overwrite bool) error {

	// prepare vault API path
	path := fmt.Sprintf("%sdata/%s", s.Mountpath, s.Path)

	// check if secret already exists
	r, err := v.Client.Read(ctx, path)
	if err != nil {
		if !vault.IsErrorStatus(err, 404) {
			return err
		}
	}

	// skip if secret exists
	if r == nil || overwrite {
		if _, err := v.Client.Write(ctx, path, map[string]any{
			"data": s.Secret.Data,
		}); err != nil {
			return err
		}
	}

	return nil
}

// exportSecrets will recursively find all secrets in an KV engine and write
// them into the `secrets` map
func (v *Vault) exportSecrets(ctx context.Context, secrets map[string]Secret, key, mp string, depth int) error {

	s, err := v.Client.Secrets.KvV2Read(ctx, key, vault.WithMountPath(mp))
	if err != nil {
		paths, err := v.Client.Secrets.KvV2List(ctx, key, vault.WithMountPath(mp))
		if err != nil {
			var respErr *vault.ResponseError
			if errors.As(err, &respErr) {
				if respErr.StatusCode == http.StatusNotFound {
					log.Debug().Msgf("mountpath has no secrets: %s%s", mp, key)
					return nil
				}
			}
			return err
		}
		for _, k := range paths.Data.Keys {
			if depth >= 1 {
				k = fmt.Sprintf("%s%s", key, k)
			}
			if err := v.exportSecrets(ctx, secrets, k, mp, depth+1); err != nil {
				return err
			}
		}
	} else {
		secrets[s.RequestID] = Secret{
			Path:      key,
			UUID:      hash(fmt.Sprintf("%s%s", mp, key)),
			Secret:    s.Data,
			Mountpath: mp,
		}
	}

	return nil
}

// create a hash from filepath
func hash(filepath string) string {
	hash := sha256.Sum256([]byte(filepath))
	return hex.EncodeToString(hash[:])
}

// getKVMounts find all engines of type KV and returns then in a map
func (v *Vault) getKVMounts(ctx context.Context, mp string) (map[string]Mount, error) {

	mounts := make(map[string]Mount)

	// write a secret
	mlse, err := v.Client.System.MountsListSecretsEngines(ctx)
	if err != nil {
		return nil, err
	}

	// find and save only `kv` type secret mounts
	for path := range mlse.Data {
		if mp == strings.Trim(path, "/") || mp == "all" {
			mc, err := v.Client.System.MountsReadConfiguration(ctx, path)
			if err != nil {
				return nil, err
			}
			if mc.Data.Type == "kv" {
				mounts[strings.TrimSuffix(path, "/")] = Mount{
					Path: path,
					Type: mc.Data.Type,
					UUID: mc.Data.Uuid,
				}
			}
		}
	}

	return mounts, err
}
