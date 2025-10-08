package crypto

import (
	"bytes"
	"io"
	"os"

	"filippo.io/age"
)

// Age represents the Age crypto instance
type Age struct {
	Identity *age.X25519Identity
	WorkPath string
}

// New creates new Age identity and stores it in the workPath
func New(workPath string) (*Age, error) {

	identity, err := getAgeIdentity(workPath)
	if err != nil {
		return nil, err
	}

	return &Age{
		Identity: identity,
		WorkPath: workPath,
	}, nil
}

// Encrypt will encrypt the `data` payload with Age library
// and write the data to the specifiled `filename` path
func (a *Age) Encrypt(filename string, data []byte) error {

	recipient, err := age.ParseX25519Recipient(a.Identity.Recipient().String())
	if err != nil {
		return err
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	w, err := age.Encrypt(f, recipient)
	if err != nil {
		return err
	}
	defer w.Close()

	if _, err := w.Write(data); err != nil {
		return err
	}

	return nil
}

// Decrypt will decrypt the `data` payload with Age library
// and return the decrypted value as []byte
func (a *Age) Decrypt(filename string) ([]byte, error) {

	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	r, err := age.Decrypt(f, a.Identity)
	if err != nil {
		return nil, err
	}

	out := &bytes.Buffer{}
	if _, err := io.Copy(out, r); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
