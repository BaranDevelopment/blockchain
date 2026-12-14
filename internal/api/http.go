package api

import (
	"encoding/json"
	"io"
	"net/http"

	"blockchain/internal/core"
	"blockchain/internal/network"
	"blockchain/internal/node"
)

func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func Handler(n *node.Node, publish func(*core.Transaction), topology func() network.Topology) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /snapshot", func(w http.ResponseWriter, r *http.Request) {
		s, pending, blocks := n.Snapshot()
		type player struct {
			Address string
			core.Account
			Items []core.Item
		}
		var players []player
		for _, address := range s.Addresses() {
			account, _ := s.Account(address)
			players = append(players, player{address, account, s.Inventory(address)})
		}
		var links network.Topology
		if topology != nil {
			links = topology()
		}
		reply(w, 200, struct {
			Network network.Topology
			Players []player
			Pending int
			Blocks  []*core.Block
		}{links, players, pending, blocks})
	})
	mux.HandleFunc("GET /tip", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, n.Tip()) })
	mux.HandleFunc("GET /blocks/{hash}", func(w http.ResponseWriter, r *http.Request) {
		b := n.Block(r.PathValue("hash"))
		if b == nil {
			http.NotFound(w, r)
			return
		}
		reply(w, 200, b)
	})
	mux.HandleFunc("GET /players/{address}", func(w http.ResponseWriter, r *http.Request) {
		address := r.PathValue("address")
		s := n.State()
		account, ok := s.Account(address)
		if !ok {
			http.Error(w, "unknown player", 404)
			return
		}
		reply(w, 200, struct {
			core.Account
			Items []core.Item
		}{account, s.Inventory(address)})
	})
	mux.HandleFunc("POST /transactions", func(w http.ResponseWriter, r *http.Request) {
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, core.MaxTxSize))
		d.DisallowUnknownFields()
		var tx core.Transaction
		if d.Decode(&tx) != nil || d.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid transaction JSON", 400)
			return
		}
		if err := n.Submit(&tx); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if publish != nil {
			publish(&tx)
		}
		reply(w, http.StatusAccepted, map[string]string{"ID": tx.ID})
	})
	return mux
}
