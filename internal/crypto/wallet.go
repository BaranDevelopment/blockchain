package crypto

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
)

type Wallet struct {
	privateKey ed25519.PrivateKey
}

func NewWallet() (*Wallet, error) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, err
	}
	return &Wallet{privateKey: key}, nil
}

func (w *Wallet) PublicKey() ed25519.PublicKey {
	return w.privateKey.Public().(ed25519.PublicKey)
}

func AddressFromPublicKey(key ed25519.PublicKey) string {
	hash := sha256.Sum256(key)
	return hex.EncodeToString(hash[:])
}

func (w *Wallet) Address() string {
	return AddressFromPublicKey(w.PublicKey())
}

func (w *Wallet) Sign(data []byte) []byte {
	return ed25519.Sign(w.privateKey, data)
}

func Verify(address string, key ed25519.PublicKey, data, signature []byte) bool {
	return len(key) == ed25519.PublicKeySize &&
		AddressFromPublicKey(key) == address &&
		ed25519.Verify(key, data, signature)
}

// Save сохраняет незашифрованный seed в новый файл, не перезаписывая существующий кошелёк.
func (w *Wallet) Save(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(w.privateKey.Seed())
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

func LoadWallet(path string) (*Wallet, error) {
	seed, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(seed) != ed25519.SeedSize {
		return nil, errors.New("invalid wallet seed size")
	}
	return &Wallet{privateKey: ed25519.NewKeyFromSeed(seed)}, nil
}
