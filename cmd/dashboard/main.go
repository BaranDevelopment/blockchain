// Отдельный локальный клиент. Доступ к ключам есть только у формы демоперевода.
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

	"blockchain/internal/core"
	"blockchain/pkg/client"
)

//go:embed index.html
var page []byte

var demo = map[string]string{core.Alice: "Alice", core.Bob: "Bob", core.Charlie: "Charlie"}
var reader = &http.Client{Timeout: 1500 * time.Millisecond}

func nodeURL(r *http.Request) string {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 || id > 4 {
		return ""
	}
	return fmt.Sprintf("http://127.0.0.1:%d", 8079+id)
}

func snapshot(w http.ResponseWriter, r *http.Request) {
	base := nodeURL(r)
	if base == "" {
		http.NotFound(w, r)
		return
	}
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

func send(w http.ResponseWriter, r *http.Request) {
	base := nodeURL(r)
	if base == "" {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var form struct{ From, To, Item, Amount string }
	if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&form) != nil {
		http.Error(w, "Неверный формат перевода", 400)
		return
	}
	amount, err := strconv.ParseUint(form.Amount, 10, 64)
	name := demo[form.From]
	if err != nil || name == "" || form.From == form.To || (amount == 0 && form.Item == "") {
		http.Error(w, "Выберите получателя и укажите предмет или сумму", 400)
		return
	}
	wallet, err := client.LoadWallet("demo/" + strings.ToLower(name) + ".wallet")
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
	mux.HandleFunc("GET /names", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(demo) })
	mux.HandleFunc("GET /nodes/{id}", snapshot)
	mux.HandleFunc("POST /nodes/{id}/send", send)
	server := &http.Server{Addr: "127.0.0.1:8090", ReadTimeout: 5 * time.Second, Handler: http.NewCrossOriginProtection().Handler(mux)}
	log.Print("http://127.0.0.1:8090")
	log.Fatal(server.ListenAndServe())
}
