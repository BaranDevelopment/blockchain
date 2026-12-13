package network

import "testing"

// TestBootstrapConnectsToKnownPeer проверяет, что после вызова Bootstrap
// у клиента появляется активное соединение с указанным Peer ID.
func TestBootstrapConnectsToKnownPeer(t *testing.T) {
	bootstrap := newTestBootstrap(t)
	client := newTestClient(t)
	connectToBootstrap(t, client, bootstrap)
	requireConnectedToBootstrap(t, client, bootstrap)
}
