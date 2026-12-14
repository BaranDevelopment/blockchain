package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"time"

	"blockchain/internal/core"
	"blockchain/internal/node"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

const syncProtocol = "/blockchain/sync/1.0.0"

// nil означает запрос вершины без тела, иначе возвращаем один блок по высоте.
func (p *P2P) StartSync(ctx context.Context, n *node.Node, bootstrap string) {
	p.host.SetStreamHandler(syncProtocol, func(s network.Stream) {
		defer s.Close()
		s.SetDeadline(time.Now().Add(5 * time.Second))
		var height *uint64
		if json.NewDecoder(io.LimitReader(s, 64)).Decode(&height) != nil {
			return
		}
		var b *core.Block
		if height == nil {
			b = n.Tip()
			b.Transactions = nil
		} else {
			b = n.At(*height)
		}
		_ = json.NewEncoder(s).Encode(b)
	})
	go func() {
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()
		discover := time.NewTicker(10 * time.Second)
		defer discover.Stop()
		for ctx.Err() == nil {
			for _, id := range p.host.Network().Peers() {
				if supported, _ := p.host.Peerstore().SupportsProtocols(id, syncProtocol); len(supported) == 0 {
					continue
				}
				if err := p.syncPeer(ctx, n, id); err != nil && ctx.Err() == nil {
					log.Printf("sync %s: %v", id, err)
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			case <-p.syncNow:
			case <-discover.C:
				if bootstrap != "" {
					if err := p.Discover(ctx, bootstrap); err != nil {
						log.Printf("discovery: %v", err)
					}
				}
			}
		}
	}()
}

func (p *P2P) Discover(ctx context.Context, address string) error {
	id, err := p.Bootstrap(ctx, address)
	if err != nil {
		return err
	}
	log.Printf("connected to bootstrap peer %s", address)
	peers, err := p.RequestPeers(ctx, id)
	if err != nil {
		return err
	}
	if err := p.ConnectToPeers(ctx, peers); err != nil {
		return err
	}
	if len(peers) > 0 {
		log.Printf("connected to %d discovered peer(s)", len(peers))
	}
	return nil
}

func (p *P2P) fetch(ctx context.Context, id peer.ID, height *uint64) (*core.Block, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	s, err := p.host.NewStream(network.WithNoDial(ctx, "chain sync"), id, syncProtocol)
	if err != nil {
		return nil, err
	}
	defer s.Close()
	deadline, _ := ctx.Deadline()
	s.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { s.Reset() })
	defer stop()
	if err := json.NewEncoder(s).Encode(height); err != nil {
		return nil, err
	}
	var b *core.Block
	if err := json.NewDecoder(io.LimitReader(s, core.MaxBlockSize+1)).Decode(&b); err != nil {
		return nil, err
	}
	if b == nil || b.Hash != b.ComputeHash() || !core.HasProof(b.Hash) || (height != nil && b.Header.Height != *height) {
		return nil, errors.New("invalid sync response")
	}
	return b, nil
}

func (p *P2P) syncPeer(ctx context.Context, n *node.Node, id peer.ID) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	tip, err := p.fetch(ctx, id, nil)
	if err != nil {
		return err
	}
	if !core.Better(tip, n.Tip()) {
		return nil
	}
	// Двоичный поиск первого неизвестного блока, включая уже сохранённые боковые ветки.
	lo, hi := uint64(1), tip.Header.Height
	for lo < hi {
		mid := lo + (hi-lo)/2
		b, err := p.fetch(ctx, id, &mid)
		if err != nil {
			return err
		}
		if n.Block(b.Hash) != nil {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	for count := 0; count < 128 && lo <= tip.Header.Height; count++ {
		b, err := p.fetch(ctx, id, &lo)
		if err != nil {
			return err
		}
		if err = n.Accept(b); err != nil && !errors.Is(err, core.ErrKnownBlock) {
			return err
		}
		lo++
	}
	return nil
}
