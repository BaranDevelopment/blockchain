package core

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"blockchain/internal/crypto"
	"github.com/stretchr/testify/require"
)

func aliceWallet(t *testing.T) *crypto.Wallet {
	t.Helper()
	path := filepath.Join(t.TempDir(), "alice.wallet")
	require.NoError(t, os.WriteFile(path, bytes.Repeat([]byte{1}, 32), 0600))
	w, err := crypto.LoadWallet(path)
	require.NoError(t, err)
	require.Equal(t, Alice, w.Address())
	return w
}

func TestLedgerRejectsWholeInvalidBlock(t *testing.T) {
	l := NewLedger()
	parent := l.LastBlock()
	tx := NewTransfer(aliceWallet(t), Bob, "item-001", 10, 0)
	require.Error(t, l.Append(testBlock(parent, tx, tx)))
	require.Equal(t, parent, l.LastBlock())
	require.Equal(t, Alice, l.State().items["item-001"].Owner)
	b := testBlock(parent, tx)
	require.NoError(t, l.Append(b))
	b.Transactions[0].Amount = 0
	require.Equal(t, uint64(10), l.LastBlock().Transactions[0].Amount)
	require.Equal(t, Bob, l.State().items["item-001"].Owner)
}
