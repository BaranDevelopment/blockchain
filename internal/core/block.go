package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

type BlockHeader struct {
	PrevHash   string
	MerkleRoot string
	Timestamp  int64
	Nonce      uint64
	Difficulty uint64
	Height     uint64
}

type Block struct {
	Header       BlockHeader
	Transactions []*Transaction
	Hash         string
}

func (b *Block) ComputeHash() string { //вычисляет хэш блока из его заголовка
	data, _ := json.Marshal(b.Header)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
