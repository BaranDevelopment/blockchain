package network

import "time"

// Bootstrap — настроенный адресат, Peers — только активные соединения.
type Topology struct {
	ID        string
	Bootstrap string
	Peers     []string
}

const (
	PeerListProtocol = "/blockchain/peer-list/1.0.0"
	PeerListTimeout  = 5 * time.Second
)
