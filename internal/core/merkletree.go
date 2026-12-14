package core

import (
	"crypto/sha256"
	"encoding/hex"
)

// Упрощённый корень Меркла: хеш конкатенации хешей транзакций
func ComputeMerkleRoot(txs []*Transaction) string {
	if len(txs) == 0 {
		return ""
	}
	h := sha256.New()
	for _, tx := range txs {
		h.Write([]byte(tx.Hash()))
	}
	return hex.EncodeToString(h.Sum(nil))
}
