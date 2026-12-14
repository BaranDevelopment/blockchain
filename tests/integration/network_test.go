package integration

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"blockchain/internal/api"
	"blockchain/internal/core"
	"blockchain/internal/network/client"
	"blockchain/internal/node"
	sdk "blockchain/pkg/client"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"
)

type playerNode struct {
	n   *node.Node
	p2p *client.P2P
	api *sdk.Client
}

func start(t *testing.T) playerNode {
	t.Helper()
	n, err := node.Open(filepath.Join(t.TempDir(), "chain.db"))
	require.NoError(t, err)
	t.Cleanup(func() { n.Close() })
	p, err := client.NewP2P("/ip4/127.0.0.1/tcp/0")
	require.NoError(t, err)
	t.Cleanup(func() { p.Close() })
	g, err := p.StartGossip(t.Context(), n)
	require.NoError(t, err)
	p.StartSync(t.Context(), n, "")
	server := httptest.NewServer(api.Handler(n, g.Transaction, nil))
	t.Cleanup(server.Close)
	done := make(chan error, 1)
	go func() { done <- n.Run(t.Context(), g.Block) }()
	t.Cleanup(func() { require.NoError(t, <-done) })
	return playerNode{n, p, sdk.New(server.URL)}
}

func wallet(t *testing.T, seed byte) *sdk.Wallet {
	t.Helper()
	path := filepath.Join(t.TempDir(), "key.wallet")
	require.NoError(t, os.WriteFile(path, bytes.Repeat([]byte{seed}, 32), 0600))
	w, err := sdk.LoadWallet(path)
	require.NoError(t, err)
	return w
}

func atHeight(t *testing.T, p playerNode, height uint64) {
	t.Helper()
	require.Eventually(t, func() bool { return p.n.Tip().Header.Height == height }, 45*time.Second, 50*time.Millisecond)
}

func TestPartitionAndRejoin(t *testing.T) {
	left, right := start(t), start(t)
	alice, admin := wallet(t, 1), wallet(t, 4)
	newcomer, err := sdk.NewWallet()
	require.NoError(t, err)

	// Две изолированные ноды тратят один предмет по-разному.
	_, err = left.api.Transfer(alice, core.Bob, "item-001", 10)
	require.NoError(t, err)
	_, err = right.api.Transfer(alice, core.Charlie, "item-001", 15)
	require.NoError(t, err)
	atHeight(t, left, 1)
	atHeight(t, right, 1)
	_, err = right.api.Grant(admin, newcomer.Address())
	require.NoError(t, err)
	atHeight(t, right, 2)

	require.NoError(t, left.p2p.ConnectToPeers(t.Context(), []peer.AddrInfo{right.p2p.LocalPeer()}))
	atHeight(t, left, 2)
	require.Equal(t, right.n.Tip(), left.n.Tip())
	require.Equal(t, right.n.State(), left.n.State())
	item, _ := left.n.State().Item("item-001")
	require.Equal(t, core.Charlie, item.Owner)
	bob, err := left.api.Player(core.Bob)
	require.NoError(t, err)
	require.Equal(t, uint64(1000), bob.Balance)
	_, err = left.api.Grant(admin, newcomer.Address())
	require.Error(t, err)
	_, err = left.api.Transfer(newcomer, core.Bob, "", 100)
	require.NoError(t, err)
	atHeight(t, right, 3)
	require.Eventually(t, func() bool { return left.n.Tip().Hash == right.n.Tip().Hash }, 15*time.Second, 50*time.Millisecond)
	bob, err = right.api.Player(core.Bob)
	require.NoError(t, err)
	require.Equal(t, uint64(1100), bob.Balance)
}
