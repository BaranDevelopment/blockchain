package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"blockchain/internal/network/client"

	"github.com/libp2p/go-libp2p/core/peer"
)

type p2pNetwork interface {
	LocalPeer() peer.AddrInfo
	Bootstrap(ctx context.Context, address string) error
	Close() error
}

type app struct {
	p2p p2pNetwork
}

func main() {
	listenAddr := flag.String("listen", "/ip4/127.0.0.1/tcp/9000", "local listen multiaddress")
	bootstrapAddr := flag.String("bootstrap", "", "bootstrap multiaddress including /p2p/<peerID>")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *listenAddr, *bootstrapAddr); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, listenAddr, bootstrapAddr string) error {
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

	local := a.p2p.LocalPeer()
	if len(local.Addrs) > 0 {
		log.Printf("P2P listening on %s/p2p/%s", local.Addrs[0], local.ID)
	}

	if bootstrapAddr != "" {
		if err := a.p2p.Bootstrap(ctx, bootstrapAddr); err != nil {
			return err
		}
		log.Printf("connected to bootstrap peer %s", bootstrapAddr)
	}

	<-ctx.Done()
	return nil
}
