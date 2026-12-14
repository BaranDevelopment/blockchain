package bootstrap

import (
	"context"
	"log"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"blockchain/internal/network"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/event"
	"github.com/libp2p/go-libp2p/core/host"
	libp2pnetwork "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/protocol/ping"
)

const (
	peerCheckInterval = 5 * time.Second
	peerPingTimeout   = time.Second
)

type Bootstrap struct {
	host host.Host

	mu    sync.RWMutex
	peers []peer.ID

	cancel context.CancelFunc
	done   chan struct{}
}

func NewBootstrap(listenAddr string) (*Bootstrap, error) {
	h, err := libp2p.New(libp2p.ListenAddrStrings(listenAddr))
	if err != nil {
		return nil, err
	}

	events, err := h.EventBus().Subscribe(new(event.EvtPeerConnectednessChanged))
	if err != nil {
		h.Close()
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	b := &Bootstrap{host: h, cancel: cancel, done: make(chan struct{})}
	h.SetStreamHandler(network.PeerListProtocol, b.sendRandomPeers)
	go b.monitorPeers(ctx, events)
	return b, nil
}

func (b *Bootstrap) LocalPeer() peer.AddrInfo {
	return peer.AddrInfo{ID: b.host.ID(), Addrs: b.host.Addrs()}
}

func (b *Bootstrap) KnownPeers() []peer.ID {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return slices.Clone(b.peers)
}

// RandomPeers выбирает от одного до всех известных пиров с адресами,
// исключая запрашивающего. Если подходящих пиров нет, возвращает пустой список.
func (b *Bootstrap) RandomPeers(requester peer.ID) []peer.AddrInfo {
	var candidates []peer.AddrInfo
	for _, id := range b.KnownPeers() {
		// До очередного ping отключившийся пир ещё может быть в KnownPeers.
		if id == requester || len(b.host.Network().ConnsToPeer(id)) == 0 {
			continue
		}
		info := b.host.Peerstore().PeerInfo(id)
		if len(info.Addrs) > 0 {
			candidates = append(candidates, info)
		}
	}
	if len(candidates) == 0 {
		return []peer.AddrInfo{}
	}

	count := 1 + rand.IntN(len(candidates))
	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	return candidates[:count]
}

func (b *Bootstrap) monitorPeers(ctx context.Context, events event.Subscription) {
	defer close(b.done)
	defer events.Close()

	ticker := time.NewTicker(peerCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-events.Out():
			if !ok {
				return
			}
			change := value.(event.EvtPeerConnectednessChanged)
			if change.Connectedness == libp2pnetwork.Connected {
				b.rememberPeer(change.Peer)
				log.Printf("peer connected to bootstrap: %s", change.Peer)
			}
		case <-ticker.C:
			b.removeUnresponsivePeers(ctx)
		}
	}
}

func (b *Bootstrap) rememberPeer(id peer.ID) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !slices.Contains(b.peers, id) {
		b.peers = append(b.peers, id)
	}
}

func (b *Bootstrap) removeUnresponsivePeers(ctx context.Context) {
	peers := slices.DeleteFunc(b.KnownPeers(), func(id peer.ID) bool {
		return ctx.Err() == nil && !b.pingPeer(ctx, id)
	})
	b.mu.Lock()
	defer b.mu.Unlock()
	b.peers = peers
}

func (b *Bootstrap) pingPeer(ctx context.Context, id peer.ID) bool {
	ctx, cancel := context.WithTimeout(ctx, peerPingTimeout)
	defer cancel()

	ctx = libp2pnetwork.WithNoDial(ctx, "bootstrap liveness check")
	result, ok := <-ping.Ping(ctx, b.host, id)
	return ok && result.Error == nil
}

func (b *Bootstrap) Close() error {
	b.cancel()
	<-b.done
	return b.host.Close()
}
