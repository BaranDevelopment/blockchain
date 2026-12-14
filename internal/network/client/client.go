package client

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"blockchain/internal/network"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

const peerConnectTimeout = 5 * time.Second

type P2P struct {
	host    host.Host
	syncNow chan struct{}
}

func NewP2P(listenAddr string) (*P2P, error) {
	h, err := libp2p.New(libp2p.ListenAddrStrings(listenAddr))
	if err != nil {
		return nil, err
	}
	return &P2P{host: h, syncNow: make(chan struct{}, 1)}, nil
}

func (p *P2P) LocalPeer() peer.AddrInfo {
	return peer.AddrInfo{ID: p.host.ID(), Addrs: p.host.Addrs()}
}

func (p *P2P) Topology(bootstrapAddr string) network.Topology {
	result := network.Topology{ID: p.host.ID().String(), Peers: []string{}}
	if info, err := peer.AddrInfoFromString(bootstrapAddr); err == nil {
		result.Bootstrap = info.ID.String()
	}
	for _, id := range p.host.Network().Peers() {
		result.Peers = append(result.Peers, id.String())
	}
	return result
}

// Bootstrap подключается по указанному адресу и возвращает Peer ID для запросов.
func (p *P2P) Bootstrap(ctx context.Context, address string) (peer.ID, error) {
	info, err := peer.AddrInfoFromString(address)
	if err != nil {
		return "", fmt.Errorf("invalid bootstrap address %q: %w", address, err)
	}
	if err := p.host.Connect(ctx, *info); err != nil {
		return "", fmt.Errorf("connect to bootstrap peer %s: %w", info.ID, err)
	}
	return info.ID, nil
}

// ConnectToPeers подключается к пирам и возвращает ошибки неудачных попыток.
// Ошибка одного подключения не мешает попробовать остальные адреса.
func (p *P2P) ConnectToPeers(ctx context.Context, peers []peer.AddrInfo) error {
	var connectErr error
	for _, info := range peers {
		if len(p.host.Network().ConnsToPeer(info.ID)) != 0 {
			continue
		}
		if err := ctx.Err(); err != nil {
			return errors.Join(connectErr, err)
		}

		dialCtx, cancel := context.WithTimeout(ctx, peerConnectTimeout)
		err := p.host.Connect(dialCtx, info)
		cancel()
		if err != nil {
			connectErr = errors.Join(connectErr, fmt.Errorf("connect to peer %s: %w", info.ID, err))
			continue
		}
		log.Printf("connected to discovered peer: %s", info.ID)
	}
	return connectErr
}

func (p *P2P) Close() error {
	return p.host.Close()
}
