package client

import (
	"context"
	"fmt"
	"testing"
	"time"

	"blockchain/internal/network/bootstrap"

	"github.com/stretchr/testify/require"
)

const testListenAddr = "/ip4/127.0.0.1/tcp/0"

// newTestBootstrap запускает Bootstrap на свободном локальном порту.
func newTestBootstrap(t *testing.T) *bootstrap.Bootstrap {
	t.Helper()
	node, err := bootstrap.NewBootstrap(testListenAddr)
	require.NoError(t, err, "create bootstrap node")
	t.Cleanup(func() { node.Close() })
	return node
}

// newTestClient запускает клиента без подключения к Bootstrap.
func newTestClient(t *testing.T) *P2P {
	t.Helper()
	client, err := NewP2P(testListenAddr)
	require.NoError(t, err, "create client node")
	t.Cleanup(func() { client.Close() })
	return client
}

// connectToBootstrap собирает полный адрес Bootstrap из адреса слушателя
// и Peer ID, затем подключает к нему клиента.
func connectToBootstrap(t *testing.T, client *P2P, server *bootstrap.Bootstrap) {
	t.Helper()
	info := server.LocalPeer()
	require.NotEmpty(t, info.Addrs, "bootstrap node has no listen address")
	address := fmt.Sprintf("%s/p2p/%s", info.Addrs[0], info.ID)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	id, err := client.Bootstrap(ctx, address)
	require.NoError(t, err, "connect to bootstrap node")
	require.Equal(t, info.ID, id)
}

// requireConnectedToBootstrap проверяет соединение в libp2p по Peer ID Bootstrap.
func requireConnectedToBootstrap(t *testing.T, client *P2P, server *bootstrap.Bootstrap) {
	t.Helper()
	id := server.LocalPeer().ID
	require.NotEmptyf(t, client.host.Network().ConnsToPeer(id), "no active connection to bootstrap peer %s", id)
}
