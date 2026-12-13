package network

import (
	"io"
	"testing"
	"time"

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
		requireConnectedToBootstrap(t, client, bootstrap)
		clientIDs = append(clientIDs, client.LocalPeer().ID)
	}

	waitForKnownPeers(t, bootstrap, time.Second, clientIDs...)
}

// TestBootstrapRemovesPeerThatDoesNotAnswerPing проверяет, что Bootstrap сначала
// запоминает клиента, а затем удаляет его из списка за отсутствие ответа на ping.
// Соединение при этом остаётся открытым.
func TestBootstrapRemovesPeerThatDoesNotAnswerPing(t *testing.T) {
	bootstrap := newTestBootstrap(t)
	client := newTestClient(t)
	ignorePings(client)
	connectToBootstrap(t, client, bootstrap)

	waitForKnownPeers(t, bootstrap, time.Second, client.LocalPeer().ID)
	waitForKnownPeers(t, bootstrap, peerCheckInterval+peerPingTimeout+time.Second)
	requireConnectedToBootstrap(t, client, bootstrap)
}

// ignorePings заставляет клиента принимать запросы ping и читать их без ответа.
func ignorePings(client *P2P) {
	client.host.SetStreamHandler(ping.ID, func(stream network.Stream) {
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
