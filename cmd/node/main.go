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
)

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

	defer func() {
		if err := p2p.Close(); err != nil {
			log.Printf("close P2P: %v", err)
		}
	}()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	gossip, err := p2p.StartGossip(ctx, n)
	if err != nil {
		return err
	}
	local := p2p.LocalPeer()
	if len(local.Addrs) > 0 {
		log.Printf("P2P listening on %s/p2p/%s", local.Addrs[0], local.ID)
	}

	if bootstrapAddr != "" {
		if err := p2p.Discover(ctx, bootstrapAddr); err != nil {
			log.Printf("discovery: %v", err)
		}
	}
	p2p.StartSync(ctx, n, bootstrapAddr)
	return n.Run(ctx, gossip.Block)
}
