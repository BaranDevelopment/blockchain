package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"blockchain/internal/core"
	"blockchain/internal/crypto"
	"github.com/stretchr/testify/require"
)

func TestRestore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chain.db")
	key := filepath.Join(dir, "alice.wallet")
	require.NoError(t, os.WriteFile(key, bytes.Repeat([]byte{1}, 32), 0600))
	w, err := crypto.LoadWallet(key)
	require.NoError(t, err)
	db, l, err := Open(path)
	require.NoError(t, err)
	parent := l.LastBlock()
	txs := []*core.Transaction{core.NewTransfer(w, core.Bob, "item-001", 10, 0)}
	b := &core.Block{Transactions: txs, Header: core.BlockHeader{Height: 1, Timestamp: parent.Header.Timestamp, PrevHash: parent.Hash, Difficulty: core.Difficulty, MerkleRoot: core.ComputeMerkleRoot(txs)}}
	for b.Hash = b.ComputeHash(); !core.HasProof(b.Hash); b.Hash = b.ComputeHash() {
		b.Header.Nonce++
	}
	_, err = l.Accept(b, db.Save)
	require.NoError(t, err)
	require.NoError(t, db.Close())
	db, restored, err := Open(path)
	require.NoError(t, err)
	defer db.Close()
	require.Equal(t, b, restored.LastBlock())
	require.Equal(t, l.State(), restored.State())
}

func TestCorruptJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chain.db")
	db, _, err := Open(path)
	require.NoError(t, err)
	require.NoError(t, db.Save(&core.Block{Hash: "corrupt"}))
	require.NoError(t, db.Close())
	for range 2 {
		_, _, err = Open(path)
		require.ErrorContains(t, err, "record 1")
	}
}

func TestPrivateIssuer(t *testing.T) {
	admin, err := crypto.NewWallet()
	require.NoError(t, err)
	player, err := crypto.NewWallet()
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "private.db")
	db, l, err := OpenFor(path, admin.Address())
	require.NoError(t, err)
	require.NoError(t, l.State().ApplyTransaction(core.NewGrant(admin, player.Address())))
	require.NoError(t, db.Close())
	_, _, err = Open(path)
	require.ErrorContains(t, err, "invalid genesis")
	db, restored, err := OpenFor(path, admin.Address())
	require.NoError(t, err)
	defer db.Close()
	require.Equal(t, l.LastBlock(), restored.LastBlock())
}
