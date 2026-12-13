package bootstrap

import (
	"encoding/json"
	"time"

	"blockchain/internal/network"

	libp2pnetwork "github.com/libp2p/go-libp2p/core/network"
)

// sendRandomPeers отправляет список обратно клиенту, запросившему его.
func (b *Bootstrap) sendRandomPeers(stream libp2pnetwork.Stream) {
	defer stream.Close()
	if err := stream.SetWriteDeadline(time.Now().Add(network.PeerListTimeout)); err != nil {
		stream.Reset()
		return
	}

	peers := b.RandomPeers(stream.Conn().RemotePeer())
	if err := json.NewEncoder(stream).Encode(peers); err != nil {
		stream.Reset()
	}
}
