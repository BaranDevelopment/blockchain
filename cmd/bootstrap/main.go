package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"blockchain/internal/network/bootstrap"

	"github.com/libp2p/go-libp2p/core/peer"
)

type bootstrapNode interface {
	LocalPeer() peer.AddrInfo
	Close() error
}

func main() {
	listenAddr := flag.String("listen", "/ip4/127.0.0.1/tcp/9001", "bootstrap listen multiaddress")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	node, err := bootstrap.NewBootstrap(*listenAddr)
	if err != nil {
		log.Fatal(err)
	}
	serve(ctx, node)
}

func serve(ctx context.Context, node bootstrapNode) {
	local := node.LocalPeer()
	if len(local.Addrs) > 0 {
		log.Printf("Bootstrap listening on %s/p2p/%s", local.Addrs[0], local.ID)
	}

	<-ctx.Done()
	if err := node.Close(); err != nil {
		log.Printf("close bootstrap: %v", err)
	}
}
