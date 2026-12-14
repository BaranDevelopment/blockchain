package crypto

import "crypto/sha256"

type Wallet struct {
	Address    string
	PrivateKey []byte // в реальности — ECDSA
	PublicKey  []byte
}

func (w *Wallet) Sign(data []byte) []byte {
	// заглушка: в реальности — ECDSA/secp256k1
	h := sha256.Sum256(append(w.PrivateKey, data...))
	return h[:]
}
