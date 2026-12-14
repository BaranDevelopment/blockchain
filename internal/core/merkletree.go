package core

import (
	"crypto/sha256"
	"encoding/hex"
)

// На нечётном уровне последний узел образует пару с самим собой.
func ComputeMerkleRoot(txs []*Transaction) string {
	if len(txs) == 0 {
		return ""
	}
	level := make([]string, len(txs))
	for i, tx := range txs {
		level[i] = tx.Hash()
	}
	for len(level) > 1 {
		if len(level)%2 != 0 {
			level = append(level, level[len(level)-1])
		}
		for i := 0; i < len(level); i += 2 {
			hash := sha256.Sum256([]byte(level[i] + level[i+1]))
			level[i/2] = hex.EncodeToString(hash[:])
		}
		level = level[:len(level)/2]
	}
	return level[0]
}
