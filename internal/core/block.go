package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

const (
	Difficulty      = 4
	MaxTransactions = 100
	MaxBlockSize    = 1 << 20
	MaxTxSize       = 8192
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

func (b *Block) ComputeHash() string {
	data, _ := json.Marshal(b.Header)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func HasProof(hash string) bool { return strings.HasPrefix(hash, "0000") }

func (b *Block) Validate(parent *Block) error {
	if b == nil || parent == nil || b.Header.PrevHash != parent.Hash || b.Header.Height != parent.Header.Height+1 {
		return errors.New("invalid block parent or height")
	}
	if b.Header.Timestamp < parent.Header.Timestamp || b.Header.Timestamp > time.Now().Unix()+120 {
		return errors.New("invalid block timestamp")
	}
	if b.Header.Difficulty != Difficulty || !HasProof(b.Hash) || b.Hash != b.ComputeHash() {
		return errors.New("invalid proof of work")
	}
	if len(b.Transactions) == 0 || len(b.Transactions) > MaxTransactions {
		return errors.New("invalid transaction count")
	}
	for _, tx := range b.Transactions {
		if tx == nil || tx.ID != tx.Hash() {
			return errors.New("invalid transaction ID")
		}
	}
	data, _ := json.Marshal(b)
	if len(data) > MaxBlockSize || b.Header.MerkleRoot != ComputeMerkleRoot(b.Transactions) {
		return errors.New("invalid block body")
	}
	return nil
}

func (tx Transaction) Clone() *Transaction {
	tx.PublicKey = slices.Clone(tx.PublicKey)
	tx.Signature = slices.Clone(tx.Signature)
	return &tx
}

func (b Block) Clone() *Block {
	b.Transactions = slices.Clone(b.Transactions)
	for i, tx := range b.Transactions {
		b.Transactions[i] = tx.Clone()
	}
	return &b
}
