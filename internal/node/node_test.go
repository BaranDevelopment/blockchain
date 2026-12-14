package node

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"blockchain/internal/core"
	"blockchain/internal/crypto"
	"github.com/stretchr/testify/require"
)

func TestMineAndRestore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "node.db")
	n, err := Open(path)
	require.NoError(t, err)
	key := filepath.Join(dir, "alice.wallet")
	require.NoError(t, os.WriteFile(key, bytes.Repeat([]byte{1}, 32), 0600))
	w, err := crypto.LoadWallet(key)
	require.NoError(t, err)
	tx := core.NewTransfer(w, core.Bob, "item-001", 10, 0)
	require.NoError(t, n.Submit(tx))
	require.Error(t, n.Submit(tx))
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	require.NoError(t, n.Run(ctx, func(*core.Block) { cancel() }))
	require.Equal(t, uint64(1), n.Tip().Header.Height)
	require.NoError(t, n.Close())
	n, err = Open(path)
	require.NoError(t, err)
	defer n.Close()
	item, ok := n.State().Item("item-001")
	require.True(t, ok)
	require.Equal(t, core.Bob, item.Owner)
	require.Error(t, n.Submit(tx))
}
