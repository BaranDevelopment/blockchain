package mining

import (
	"context"
	"errors"
	"time"

	"blockchain/internal/core"
)

// Mine работает со снимком mempool, не удерживая блокировку ноды.
func Mine(ctx context.Context, parent *core.Block, txs []*core.Transaction) (*core.Block, error) {
	if len(txs) == 0 || len(txs) > core.MaxTransactions {
		return nil, errors.New("invalid transaction count")
	}
	b := &core.Block{Transactions: txs, Header: core.BlockHeader{
		Height: parent.Header.Height + 1, PrevHash: parent.Hash,
		Timestamp:  max(time.Now().Unix(), parent.Header.Timestamp),
		Difficulty: core.Difficulty, MerkleRoot: core.ComputeMerkleRoot(txs),
	}}
	for ; ctx.Err() == nil; b.Header.Nonce++ {
		b.Hash = b.ComputeHash()
		if core.HasProof(b.Hash) {
			return b, nil
		}
	}
	return nil, ctx.Err()
}
