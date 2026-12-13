package bootstrap

import (
	"io"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/protocol/ping"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBootstrapRemembersMultipleClients проверяет, что три клиента подключаются
// к одному Bootstrap и все три Peer ID появляются в его списке.
func TestBootstrapRemembersMultipleClients(t *testing.T) {
	bootstrap := newTestBootstrap(t)
	var clientIDs []peer.ID
	for range 3 {
		client := newTestClient(t)
		connectToBootstrap(t, client, bootstrap)
		clientIDs = append(clientIDs, client.ID())
	}

	waitForKnownPeers(t, bootstrap, time.Second, clientIDs...)
}

// TestBootstrapRandomPeersExcludesRequester проверяет, что Bootstrap не возвращает
// клиенту его собственный адрес, а единственного другого пира выбирает всегда.
func TestBootstrapRandomPeersExcludesRequester(t *testing.T) {
	bootstrap := newTestBootstrap(t)
	requester := newTestClient(t)
	connectToBootstrap(t, requester, bootstrap)

	requesterID := requester.ID()
	waitForKnownPeers(t, bootstrap, time.Second, requesterID)
	require.Empty(t, bootstrap.RandomPeers(requesterID))

	other := newTestClient(t)
	connectToBootstrap(t, other, bootstrap)
	otherID := other.ID()

	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		peers := bootstrap.RandomPeers(requesterID)
		if assert.Len(collect, peers, 1) {
			assert.Equal(collect, otherID, peers[0].ID)
			assert.NotEmpty(collect, peers[0].Addrs)
		}
	}, time.Second, 10*time.Millisecond)
}

// TestBootstrapRemovesPeerThatDoesNotAnswerPing проверяет, что Bootstrap сначала
// запоминает клиента, а затем удаляет его из списка за отсутствие ответа на ping.
// Соединение при этом остаётся открытым.
func TestBootstrapRemovesPeerThatDoesNotAnswerPing(t *testing.T) {
	bootstrap := newTestBootstrap(t)
	client := newTestClient(t)
	ignorePings(client)
	connectToBootstrap(t, client, bootstrap)

	waitForKnownPeers(t, bootstrap, time.Second, client.ID())
	waitForKnownPeers(t, bootstrap, peerCheckInterval+peerPingTimeout+time.Second)
	require.NotEmpty(t, client.Network().ConnsToPeer(bootstrap.LocalPeer().ID))
}

// ignorePings заставляет клиента принимать запросы ping и читать их без ответа.
func ignorePings(client host.Host) {
	client.SetStreamHandler(ping.ID, func(stream network.Stream) {
		defer stream.Close()
		io.Copy(io.Discard, stream)
	})
}

// waitForKnownPeers ждёт, пока список будет содержать указанные Peer ID в любом порядке.
// Вызов без Peer ID ожидает пустой список.
func waitForKnownPeers(t *testing.T, bootstrap *Bootstrap, timeout time.Duration, want ...peer.ID) {
	t.Helper()
	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		assert.ElementsMatch(collect, want, bootstrap.KnownPeers())
	}, timeout, 10*time.Millisecond)
}
