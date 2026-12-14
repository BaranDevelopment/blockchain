package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"slices"
	"time"

	"blockchain/internal/network"

	libp2pnetwork "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

const maxPeerListSize = 1 << 20
const neighborLimit = 2

// Проверяем связи независимо от загрузки блоков у медленных пиров.
func (p *P2P) maintainMesh(ctx context.Context, address string) {
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := p.Discover(ctx, address); err != nil && ctx.Err() == nil {
				log.Printf("discovery: %v", err)
			}
		}
	}
}

func (p *P2P) neighbors(bootstrap peer.ID) []peer.ID {
	return slices.DeleteFunc(p.host.Network().Peers(), func(id peer.ID) bool { return id == bootstrap })
}

func (p *P2P) Discover(ctx context.Context, address string) error {
	info, err := peer.AddrInfoFromString(address)
	if err != nil {
		return fmt.Errorf("invalid bootstrap address: %w", err)
	}
	net := p.host.Network()
	neighbors := p.neighbors(info.ID)
	// Новичок может подключиться даже к заполненной ноде. Иначе первые три
	// участника замкнутся в треугольник и четвёртому некуда будет подключиться.
	if len(neighbors) > neighborLimit {
		rand.Shuffle(len(neighbors), func(i, j int) { neighbors[i], neighbors[j] = neighbors[j], neighbors[i] })
		for _, id := range neighbors[neighborLimit:] {
			if err := net.ClosePeer(id); err != nil {
				return err
			}
		}
	}
	if len(net.ConnsToPeer(info.ID)) == 0 {
		dial, cancel := context.WithTimeout(ctx, peerConnectTimeout)
		defer cancel()
		if err := p.host.Connect(dial, *info); err != nil {
			return err
		}
		log.Printf("connected to bootstrap peer %s", address)
	}
	if len(neighbors) >= neighborLimit {
		return nil
	}
	peers, err := p.RequestPeers(ctx, info.ID)
	if err != nil {
		return err
	}
	peers = slices.DeleteFunc(peers, func(candidate peer.AddrInfo) bool {
		return candidate.ID == info.ID || candidate.ID == p.host.ID() || len(net.ConnsToPeer(candidate.ID)) != 0
	})
	free := max(0, neighborLimit-len(p.neighbors(info.ID)))
	err = p.ConnectToPeers(ctx, peers[:min(free, len(peers))])
	if count := len(p.neighbors(info.ID)); count > len(neighbors) {
		log.Printf("connected to %d discovered peer(s)", count)
	}
	return err
}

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
