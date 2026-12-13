package client

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestRequestPeers проверяет запрос по libp2p: сначала список пуст, затем
// клиент получает ID и адрес второго участника без подключения к нему.
func TestRequestPeers(t *testing.T) {
	bootstrap := newTestBootstrap(t)
	client := newTestClient(t)
	connectToBootstrap(t, client, bootstrap)

	bootstrapID := bootstrap.LocalPeer().ID
	peers, err := client.RequestPeers(t.Context(), bootstrapID)
	require.NoError(t, err)
	require.Empty(t, peers)

	other := newTestClient(t)
	connectToBootstrap(t, other, bootstrap)
	otherID := other.LocalPeer().ID
	clientID := client.LocalPeer().ID
	require.Eventually(t, func() bool {
		return len(bootstrap.RandomPeers(clientID)) == 1
	}, time.Second, 10*time.Millisecond, "bootstrap should learn the other peer's address")

	peers, err = client.RequestPeers(t.Context(), bootstrapID)
	require.NoError(t, err)
	require.Len(t, peers, 1)
	require.Equal(t, otherID, peers[0].ID)
	require.NotEmpty(t, peers[0].Addrs)
	require.Empty(t, client.host.Network().ConnsToPeer(otherID))
}
