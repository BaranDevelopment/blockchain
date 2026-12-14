package client

import (
	"encoding/json"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"blockchain/internal/network"
	libnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"
)

func TestMeshRequestsOnlyMissingNeighbors(t *testing.T) {
	p, server := newTestClient(t), newTestClient(t)
	info := server.LocalPeer()
	address := info.Addrs[0].String() + "/p2p/" + info.ID.String()
	a, b, c := newTestClient(t), newTestClient(t), newTestClient(t)
	var requests atomic.Int32
	// Худший случай: Bootstrap каждый раз отдаёт весь список.
	server.host.SetStreamHandler(network.PeerListProtocol, func(stream libnet.Stream) {
		defer stream.Close()
		if requests.Add(1) == 1 {
			_ = json.NewEncoder(stream).Encode([]peer.AddrInfo{a.LocalPeer(), b.LocalPeer(), c.LocalPeer()})
		} else {
			_ = json.NewEncoder(stream).Encode([]peer.AddrInfo{b.LocalPeer(), c.LocalPeer()})
		}
	})
	for range 4 {
		require.NoError(t, p.Discover(t.Context(), address))
	}
	require.Equal(t, int32(1), requests.Load())
	require.ElementsMatch(t, []peer.ID{a.host.ID(), b.host.ID()}, p.neighbors(info.ID))

	require.NoError(t, p.host.Network().ClosePeer(a.host.ID()))
	require.NoError(t, p.Discover(t.Context(), address))
	require.Equal(t, int32(2), requests.Load())
	require.ElementsMatch(t, []peer.ID{b.host.ID(), c.host.ID()}, p.neighbors(info.ID))
	require.Contains(t, p.host.Network().Peers(), info.ID)
}

func TestMeshAdmitsFourthNodeAndRepairsAfterLeave(t *testing.T) {
	server := newTestBootstrap(t)
	info := server.LocalPeer()
	address := info.Addrs[0].String() + "/p2p/" + info.ID.String()
	var nodes []*P2P
	settle := func() {
		t.Helper()
		require.Eventually(t, func() bool {
			for _, p := range nodes {
				if err := p.Discover(t.Context(), address); err != nil {
					return false
				}
			}
			for _, p := range nodes {
				links := p.neighbors(info.ID)
				if len(links) != 2 || !slices.Contains(p.host.Network().Peers(), info.ID) {
					return false
				}
				for _, id := range links {
					if !slices.ContainsFunc(nodes, func(other *P2P) bool {
						return other.host.ID() == id && slices.Contains(other.neighbors(info.ID), p.host.ID())
					}) {
						return false
					}
				}
			}
			return true
		}, 15*time.Second, 50*time.Millisecond)
	}
	for range 3 {
		nodes = append(nodes, newTestClient(t))
	}
	settle()
	nodes = append(nodes, newTestClient(t))
	settle()
	require.NoError(t, nodes[3].Close())
	nodes = nodes[:3]
	settle()
}
