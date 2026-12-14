package client

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"blockchain/internal/core"
	"blockchain/internal/crypto"
	"blockchain/internal/mining"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"
)

func TestLatePeerSync(t *testing.T) {
	a, b := testNode(t), testNode(t)
	key := filepath.Join(t.TempDir(), "alice.wallet")
	require.NoError(t, os.WriteFile(key, bytes.Repeat([]byte{1}, 32), 0600))
	w, err := crypto.LoadWallet(key)
	require.NoError(t, err)
	for nonce := range uint64(2) {
		block, err := mining.Mine(t.Context(), a.Tip(), []*core.Transaction{core.NewTransfer(w, core.Bob, "", 10, nonce)})
		require.NoError(t, err)
		require.NoError(t, a.Accept(block))
	}
	p, q := newTestClient(t), newTestClient(t)
	p.StartSync(t.Context(), a, "")
	q.StartSync(t.Context(), b, "")
	require.NoError(t, q.ConnectToPeers(t.Context(), []peer.AddrInfo{p.LocalPeer()}))
	require.Eventually(t, func() bool { return b.Tip().Hash == a.Tip().Hash }, 10*time.Second, 50*time.Millisecond)
	require.Equal(t, a.State(), b.State())
}
