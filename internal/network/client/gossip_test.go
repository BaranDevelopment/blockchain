package client

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"blockchain/internal/core"
	"blockchain/internal/crypto"
	"blockchain/internal/node"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"
)

func testNode(t *testing.T) *node.Node {
	t.Helper()
	n, err := node.Open(filepath.Join(t.TempDir(), "chain.db"))
	require.NoError(t, err)
	t.Cleanup(func() { n.Close() })
	return n
}

func TestGossipTransferAndBlock(t *testing.T) {
	p, q := newTestClient(t), newTestClient(t)
	a, b := testNode(t), testNode(t)
	g, err := p.StartGossip(t.Context(), a)
	require.NoError(t, err)
	h, err := q.StartGossip(t.Context(), b)
	require.NoError(t, err)
	require.NoError(t, p.ConnectToPeers(t.Context(), []peer.AddrInfo{q.LocalPeer()}))
	require.Eventually(t, func() bool { return len(g.tx.ListPeers()) == 1 && len(h.block.ListPeers()) == 1 }, 10*time.Second, 20*time.Millisecond)
	key := filepath.Join(t.TempDir(), "alice.wallet")
	require.NoError(t, os.WriteFile(key, bytes.Repeat([]byte{1}, 32), 0600))
	w, err := crypto.LoadWallet(key)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- b.Run(t.Context(), h.Block) }()
	t.Cleanup(func() { require.NoError(t, <-done) })
	g.Transaction(core.NewTransfer(w, core.Bob, "", 1, 0))
	require.Eventually(t, func() bool { return a.Tip().Header.Height == 1 }, 30*time.Second, 20*time.Millisecond)
	require.Equal(t, a.Tip(), b.Tip())
}
