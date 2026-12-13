package bootstrap

import (
	"context"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/stretchr/testify/require"
)

const testListenAddr = "/ip4/127.0.0.1/tcp/0"

// newTestBootstrap запускает Bootstrap на свободном локальном порту.
func newTestBootstrap(t *testing.T) *Bootstrap {
	t.Helper()
	node, err := NewBootstrap(testListenAddr)
	require.NoError(t, err, "create bootstrap node")
	t.Cleanup(func() { node.Close() })
	return node
}

// newTestClient создаёт libp2p-участника для проверки поведения Bootstrap.
func newTestClient(t *testing.T) host.Host {
	t.Helper()
	client, err := libp2p.New(libp2p.ListenAddrStrings(testListenAddr))
	require.NoError(t, err, "create test peer")
	t.Cleanup(func() { client.Close() })
	return client
}

// connectToBootstrap подключает тестового участника к Bootstrap.
func connectToBootstrap(t *testing.T, client host.Host, bootstrap *Bootstrap) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, client.Connect(ctx, bootstrap.LocalPeer()), "connect to bootstrap node")
}
