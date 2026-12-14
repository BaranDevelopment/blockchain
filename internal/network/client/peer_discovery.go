package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"blockchain/internal/network"

	libp2pnetwork "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

const maxPeerListSize = 1 << 20

// RequestPeers запрашивает список пиров у уже подключённого Bootstrap.
// Открытие потока служит запросом, а ответ содержит Peer ID и адреса.
func (p *P2P) RequestPeers(ctx context.Context, bootstrapID peer.ID) ([]peer.AddrInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, network.PeerListTimeout)
	defer cancel()

	stream, err := p.host.NewStream(libp2pnetwork.WithNoDial(ctx, "request peer list"), bootstrapID, network.PeerListProtocol)
	if err != nil {
		return nil, fmt.Errorf("open peer list stream: %w", err)
	}
	defer stream.Close()
	stop := context.AfterFunc(ctx, func() { stream.Reset() })
	defer stop()

	var peers []peer.AddrInfo
	if err := json.NewDecoder(io.LimitReader(stream, maxPeerListSize)).Decode(&peers); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("read peer list: %w", err)
	}
	return peers, nil
}
