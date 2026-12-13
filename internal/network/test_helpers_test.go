package network

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const testListenAddr = "/ip4/127.0.0.1/tcp/0"

// newTestBootstrap запускает Bootstrap на свободном локальном порту.
func newTestBootstrap(t *testing.T) *Bootstrap {
	t.Helper()
	bootstrap, err := NewBootstrap(testListenAddr)
	require.NoError(t, err, "create bootstrap node")
	t.Cleanup(func() { bootstrap.Close() })
	return bootstrap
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
func connectToBootstrap(t *testing.T, client *P2P, bootstrap *Bootstrap) {
	t.Helper()
	info := bootstrap.LocalPeer()
	require.NotEmpty(t, info.Addrs, "bootstrap node has no listen address")
	address := fmt.Sprintf("%s/p2p/%s", info.Addrs[0], info.ID)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, client.Bootstrap(ctx, address), "connect to bootstrap node")
}

// requireConnectedToBootstrap проверяет соединение в libp2p по Peer ID Bootstrap.
func requireConnectedToBootstrap(t *testing.T, client *P2P, bootstrap *Bootstrap) {
	t.Helper()
	id := bootstrap.LocalPeer().ID
	require.NotEmptyf(t, client.host.Network().ConnsToPeer(id), "no active connection to bootstrap peer %s", id)
}
