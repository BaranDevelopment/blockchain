package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"blockchain/internal/api"
	"blockchain/internal/core"
	"blockchain/internal/network"
	"blockchain/internal/network/client"
	"blockchain/internal/node"
)

func main() {
	listenAddr := flag.String("listen", "/ip4/127.0.0.1/tcp/9000", "local listen multiaddress")
	bootstrapAddr := flag.String("bootstrap", "", "bootstrap multiaddress including /p2p/<peerID>")
	db := flag.String("db", "chain.db", "block database")
	httpAddr := flag.String("http", "127.0.0.1:8080", "HTTP API address")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *listenAddr, *bootstrapAddr, *db, *httpAddr); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, listenAddr, bootstrapAddr, path, httpAddr string) error {
	issuer := os.Getenv("GAME_ISSUER")
	if issuer == "" {
		issuer = core.Issuer
	}
	n, err := node.OpenFor(path, issuer)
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
	listener, err := net.Listen("tcp", httpAddr)
	if err != nil {
		return err
	}
	handler := api.Handler(n, gossip.Transaction, func() network.Topology { return p2p.Topology(bootstrapAddr) })
	server := &http.Server{Handler: handler, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	done := make(chan error, 1)
	go func() {
		err := server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		done <- err
		cancel()
	}()
	log.Printf("HTTP listening on %s", listener.Addr())
	err = n.Run(ctx, gossip.Block)
	cancel()
	return errors.Join(err, server.Close(), <-done)
}
