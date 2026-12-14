// Локальный клиент для демонстрационной сети. Ключи остаются на диске.
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"blockchain/pkg/client"
)

//go:embed index.html
var page []byte

var reader = &http.Client{Timeout: 1500 * time.Millisecond}

func withNode(handle func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 || id > 4 {
			http.NotFound(w, r)
			return
		}
		handle(w, r, fmt.Sprintf("http://127.0.0.1:%d", 8079+id))
	}
}

func snapshot(w http.ResponseWriter, r *http.Request, base string) {
	res, err := reader.Get(base + "/snapshot")
	if err != nil {
		http.Error(w, "Нет соединения", 502)
		return
	}
	defer res.Body.Close()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.StatusCode)
	io.Copy(w, res.Body)
}

func send(w http.ResponseWriter, r *http.Request, base string) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var form struct{ From, To, Item, Amount string }
	if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&form) != nil {
		http.Error(w, "Неверный формат перевода", 400)
		return
	}
	amount, err := strconv.ParseUint(form.Amount, 10, 64)
	name := playerNames()[form.From]
	if err != nil || name == "" || form.From == form.To || (amount == 0 && form.Item == "") {
		http.Error(w, "Выберите получателя и укажите предмет или сумму", 400)
		return
	}
	path := playerPath(name)
	if demo[form.From] != "" {
		path = "demo/" + strings.ToLower(name) + ".wallet"
	}
	wallet, err := client.LoadWallet(path)
	if err != nil || wallet.Address() != form.From {
		http.Error(w, "Нет демокошелька. Запустите go run ./tests/demo", 400)
		return
	}
	id, err := client.New(base).Transfer(wallet, form.To, form.Item, amount)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	fmt.Fprint(w, id)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Write(page)
	})
	mux.HandleFunc("GET /names", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(playerNames()) })
	mux.HandleFunc("GET /nodes/{id}", withNode(snapshot))
	mux.HandleFunc("POST /nodes/{id}/players", withNode(register))
	mux.HandleFunc("POST /nodes/{id}/send", withNode(send))
	server := &http.Server{Addr: "127.0.0.1:8090", ReadTimeout: 5 * time.Second, Handler: http.NewCrossOriginProtection().Handler(mux)}
	log.Print("http://127.0.0.1:8090")
	log.Fatal(server.ListenAndServe())
}
