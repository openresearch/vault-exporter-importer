package crypto

import (
	"errors"
	"fmt"
	"os"

	"filippo.io/age"
)

// getAgeIdentity returns *age.X25519Identity object
// Tt tries to load an existing private key file and return *age.X25519Identity.
// If the private key file does not exist, it will create and reterun
// a new *age.X25519Identity.
func getAgeIdentity(workPath string) (*age.X25519Identity, error) {

	pk, ok := os.LookupEnv("AGE_PRIVATE_KEY")
	if !ok {
		keyFile := fmt.Sprintf("%s/.age.privatekey", workPath)

		privateKey, err := os.ReadFile(keyFile)
		if err != nil {
			// if privatekey file doesn not exist,
			// we create and return new identity
			if errors.Is(err, os.ErrNotExist) {
				return createIdentity(workPath)
			} else {
				return nil, err
			}
		}
		pk = string(privateKey)
	}

	identity, err := age.ParseX25519Identity(pk)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

// createIdentity will create new *age.X25519Identity, save it to `workPath`
// as files and return it to the caller
func createIdentity(workPath string) (*age.X25519Identity, error) {

	identity, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, err
	}

	fmt.Printf("age: %s\n", identity.String())
	if err := os.WriteFile(
		fmt.Sprintf("%s/.age.publickey", workPath),
		[]byte(identity.Recipient().String()),
		0400,
	); err != nil {
		return nil, err
	}

	if err := os.WriteFile(
		fmt.Sprintf("%s/.age.privatekey", workPath),
		[]byte(identity.String()),
		0400,
	); err != nil {
		return nil, err
	}

	return identity, nil

}
