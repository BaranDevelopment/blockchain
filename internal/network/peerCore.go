package network

import (
	"context"
	"fmt"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

type P2P struct {
	host host.Host
}

func NewP2P(listenAddr string) (*P2P, error) {
	h, err := libp2p.New(libp2p.ListenAddrStrings(listenAddr))
	if err != nil {
		return nil, err
	}
	return &P2P{host: h}, nil
}

func (p *P2P) LocalPeer() peer.AddrInfo {
	return peer.AddrInfo{ID: p.host.ID(), Addrs: p.host.Addrs()}
}

func (p *P2P) Bootstrap(ctx context.Context, address string) error {
	info, err := peer.AddrInfoFromString(address)
	if err != nil {
		return fmt.Errorf("invalid bootstrap address %q: %w", address, err)
	}
	if err := p.host.Connect(ctx, *info); err != nil {
		return fmt.Errorf("connect to bootstrap peer %s: %w", info.ID, err)
	}
	return nil
}

func (p *P2P) Close() error {
	return p.host.Close()
}
