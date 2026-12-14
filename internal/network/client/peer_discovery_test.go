package client

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestRequestAndConnectToPeers проверяет, что клиент получает адрес
// второго участника от Bootstrap и затем подключается к нему напрямую.
func TestRequestAndConnectToPeers(t *testing.T) {
	bootstrap := newTestBootstrap(t)
	client := newTestClient(t)
	connectToBootstrap(t, client, bootstrap)

	bootstrapID := bootstrap.LocalPeer().ID
	address := bootstrap.LocalPeer().Addrs[0].String() + "/p2p/" + bootstrapID.String()
	links := client.Topology(address)
	require.Equal(t, bootstrapID.String(), links.Bootstrap)
	require.Equal(t, []string{links.Bootstrap}, links.Peers)
	peers, err := client.RequestPeers(t.Context(), bootstrapID)
	require.NoError(t, err)
	require.Empty(t, peers)
	require.NoError(t, client.ConnectToPeers(t.Context(), peers))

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

	require.NoError(t, client.ConnectToPeers(t.Context(), peers))
	require.NotEmpty(t, client.host.Network().ConnsToPeer(otherID))
	require.ElementsMatch(t, []string{links.Bootstrap, otherID.String()}, client.Topology(address).Peers)
	require.NoError(t, client.host.Network().ClosePeer(otherID))
	require.Eventually(t, func() bool { return len(client.Topology(address).Peers) == 1 }, time.Second, 10*time.Millisecond)
}
