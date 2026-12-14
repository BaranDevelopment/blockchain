package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"blockchain/internal/network/client"
	"blockchain/internal/node"

	"github.com/libp2p/go-libp2p/core/peer"
)

type p2pNetwork interface {
	LocalPeer() peer.AddrInfo
	Bootstrap(ctx context.Context, address string) (peer.ID, error)
	RequestPeers(ctx context.Context, bootstrapID peer.ID) ([]peer.AddrInfo, error)
	ConnectToPeers(ctx context.Context, peers []peer.AddrInfo) error
	Close() error
}

type app struct {
	p2p p2pNetwork
}

func main() {
	listenAddr := flag.String("listen", "/ip4/127.0.0.1/tcp/9000", "local listen multiaddress")
	bootstrapAddr := flag.String("bootstrap", "", "bootstrap multiaddress including /p2p/<peerID>")
	db := flag.String("db", "chain.db", "block database")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *listenAddr, *bootstrapAddr, *db); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, listenAddr, bootstrapAddr, path string) error {
	n, err := node.Open(path)
	if err != nil {
		return err
	}
	defer n.Close()
	p2p, err := client.NewP2P(listenAddr)
	if err != nil {
		return err
	}

	a := app{p2p: p2p}
	defer func() {
		if err := a.p2p.Close(); err != nil {
			log.Printf("close P2P: %v", err)
		}
	}()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	gossip, err := p2p.StartGossip(ctx, n)
	if err != nil {
		return err
	}
	local := a.p2p.LocalPeer()
	if len(local.Addrs) > 0 {
		log.Printf("P2P listening on %s/p2p/%s", local.Addrs[0], local.ID)
	}

	if bootstrapAddr != "" {
		bootstrapID, err := a.p2p.Bootstrap(ctx, bootstrapAddr)
		if err != nil {
			return err
		}
		log.Printf("connected to bootstrap peer %s", bootstrapAddr)

		peers, err := a.p2p.RequestPeers(ctx, bootstrapID)
		if err != nil {
			return err
		}
		if err := a.p2p.ConnectToPeers(ctx, peers); err != nil {
			log.Printf("connect to discovered peers: %v", err)
		} else if len(peers) > 0 {
			log.Printf("connected to %d discovered peer(s)", len(peers))
		}
	}

	return n.Run(ctx, gossip.Block)
}
