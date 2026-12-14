package main

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"blockchain/internal/core"
	"blockchain/pkg/client"
)

var demo = map[string]string{core.Alice: "Alice", core.Bob: "Bob", core.Charlie: "Charlie"}
var validName = regexp.MustCompile(`^[\p{L}0-9_-]{1,20}$`)
var createMu sync.Mutex

const playerDir = "demo/players"

func playerPath(name string) string { return filepath.Join(playerDir, name+".wallet") }

// Имена локальны: блокчейн идентифицирует игрока по адресу кошелька.
func playerNames() map[string]string {
	names := maps.Clone(demo)
	files, _ := os.ReadDir(playerDir)
	for _, file := range files {
		name, ok := strings.CutSuffix(file.Name(), ".wallet")
		if !ok || !validName.MatchString(name) || !file.Type().IsRegular() {
			continue
		}
		if w, err := client.LoadWallet(playerPath(name)); err == nil && w.Address() != core.Issuer {
			names[w.Address()] = name
		}
	}
	return names
}

func playerWallet(name string) (*client.Wallet, error) {
	createMu.Lock()
	defer createMu.Unlock()
	if !validName.MatchString(name) || strings.EqualFold(name, "admin") {
		return nil, errors.New("Укажите имя до 20 символов: буквы, цифры, дефис или подчёркивание")
	}
	for addr, existing := range playerNames() {
		if strings.EqualFold(existing, name) {
			if demo[addr] != "" || name != existing {
				return nil, errors.New("Имя уже занято")
			}
			// Если выдача не попала в блок, повторяем её для того же адреса.
			return client.LoadWallet(playerPath(name))
		}
	}
	if err := os.MkdirAll(playerDir, 0700); err != nil {
		return nil, err
	}
	wallet, err := client.NewWallet()
	if err != nil {
		return nil, err
	}
	return wallet, wallet.Save(playerPath(name))
}

func register(w http.ResponseWriter, r *http.Request,base string) {
	var form struct{ Name string }
	if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&form) != nil {
		http.Error(w, "Неверный формат запроса", 400)
		return
	}
	admin, err := client.LoadWallet("demo/admin.wallet")
	if err != nil || admin.Address() != core.Issuer {
		http.Error(w, "Нужен демонстрационный demo/admin.wallet", 400)
		return
	}
	name := strings.TrimSpace(form.Name)
	player, err := playerWallet(name)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	_, err = client.New(base).Grant(admin, player.Address())
	if err != nil {
		switch {
		case strings.Contains(err.Error(), "player already exists"):
			http.Error(w, "Игрок уже создан или ожидает подтверждения", 409)
		case strings.Contains(err.Error(), "invalid starter grant"):
			http.Error(w, "В этой сети выдачу подписывает другой администратор", 403)
		default:
			http.Error(w, "Не удалось получить набор. Повторите с тем же именем", 502)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"Address": player.Address(), "Name": name})
}
