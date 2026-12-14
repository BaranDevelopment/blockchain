package core

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func testBlock(parent *Block, txs ...*Transaction) *Block {
	b := &Block{Transactions: txs, Header: BlockHeader{Height: parent.Header.Height + 1, Timestamp: parent.Header.Timestamp, PrevHash: parent.Hash, Difficulty: Difficulty, MerkleRoot: ComputeMerkleRoot(txs)}}
	for {
		b.Hash = b.ComputeHash()
		if HasProof(b.Hash) {
			return b
		}
		b.Header.Nonce++
	}
}

func TestBlockIntegrity(t *testing.T) {
	_, a, b := transferSetup(t)
	parent := &Block{Hash: "parent"}
	block := testBlock(parent, NewTransfer(a, b.Address(), "", 1, 0), NewTransfer(a, b.Address(), "", 2, 1), NewTransfer(a, b.Address(), "", 3, 2))
	require.NoError(t, block.Validate(parent))
	copy := block.Clone()
	copy.Transactions[2].Amount++
	copy.Transactions[2].ID = copy.Transactions[2].Hash()
	require.Error(t, copy.Validate(parent))
	require.NoError(t, block.Validate(parent))
	block.Header.Nonce++
	require.Error(t, block.Validate(parent))
}
