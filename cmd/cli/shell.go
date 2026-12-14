package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"blockchain/internal/core"
	"blockchain/pkg/client"
)

const defaultAPI = "http://127.0.0.1:8080"

const help = `  balance     Баланс монет
  inventory   Мои предметы и их ID
  players     Игроки и адреса
  send        Пошаговый перевод
  history     Мои подтверждённые операции
  address     Адрес моего кошелька
  status      Нода, высота цепочки и баланс
  node 2      Переключиться на ноду 1–4
  exit        Выйти

  send Bob --amount 25
  send Bob --item item-001
  send Bob --item item-001 --amount 25`

type shell struct {
	in     *bufio.Scanner
	out    io.Writer
	wallet *client.Wallet
	api    string
	node   *client.Client
	names  map[string]string
}

func (s *shell) ask(prompt string) string {
	fmt.Fprint(s.out, prompt)
	if !s.in.Scan() {
		return ""
	}
	return strings.TrimSpace(s.in.Text())
}

func (s *shell) chooseWallet() string {
	fmt.Fprintln(s.out, "Кошельки игроков")
	var paths []string
	for _, pattern := range []string{"demo/*.wallet", "demo/players/*.wallet", "*.wallet"} {
		files, _ := filepath.Glob(pattern)
		for _, file := range files {
			if file == "demo/admin.wallet" {
				continue
			}
			paths = append(paths, file)
			fmt.Fprintf(s.out, "  %d  %s\n", len(paths), file)
		}
	}
	answer := s.ask("Номер или путь к .wallet (Enter — выход): ")
	if i, err := strconv.Atoi(answer); err == nil && i > 0 && i <= len(paths) {
		return paths[i-1]
	}
	return answer
}

func runShell(file, api string, in io.Reader, out io.Writer) error {
	s := &shell{in: bufio.NewScanner(in), out: out, api: api, node: client.New(api),
		names: map[string]string{core.Alice: "Alice", core.Bob: "Bob", core.Charlie: "Charlie"}}
	if file == "" {
		file = s.chooseWallet()
	}
	if file == "" {
		return s.in.Err()
	}
	w, err := client.LoadWallet(file)
	if err != nil {
		return fmt.Errorf("не удалось открыть %s: %w", file, err)
	}
	s.wallet = w
	s.loadNames()
	name := s.names[w.Address()]
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(file), ".wallet")
	}
	fmt.Fprintf(out, "\n  %s  ·  %s\n", name, w.Address())
	if err := s.status(); err != nil {
		fmt.Fprintln(out, err)
	}
	fmt.Fprintln(out, "  balance · inventory · players · send · history · help · exit")
	prompt := "\n" + name + " › "
	if out == os.Stdout && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
		if info, err := os.Stdout.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			prompt = "\n\033[1;36m" + name + " ›\033[0m "
		}
	}
	for {
		fmt.Fprint(out, prompt)
		if !s.in.Scan() {
			return s.in.Err()
		}
		args := strings.Fields(s.in.Text())
		if len(args) == 0 {
			continue
		}
		cmd := strings.ToLower(args[0])
		if cmd == "exit" || cmd == "quit" || cmd == "q" {
			return nil
		}
		if err := s.command(cmd, args[1:]); err != nil {
			fmt.Fprintln(out, "  !", err)
		}
	}
}

// Имена из локальной панели необязательны. Чужие ключи клиент не открывает.
func (s *shell) loadNames() {
	httpClient := http.Client{Timeout: 400 * time.Millisecond}
	res, err := httpClient.Get("http://127.0.0.1:8090/names")
	if err != nil {
		return
	}
	defer res.Body.Close()
	var names map[string]string
	if res.StatusCode == 200 && json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&names) == nil {
		for address, name := range names {
			if s.names[address] == "" {
				s.names[address] = name
			}
		}
	}
}

func (s *shell) label(address string) string {
	if name := s.names[address]; name != "" {
		return name
	}
	if len(address) > 16 {
		return address[:8] + "…" + address[len(address)-6:]
	}
	return address
}

func (s *shell) status() error {
	snap, err := s.node.Snapshot()
	if err != nil {
		return fmt.Errorf("нет связи с %s: %w", s.api, err)
	}
	fmt.Fprintf(s.out, "  %s  ·  Блок #%d  ·  В очереди: %d\n", s.api, snap.Blocks[0].Header.Height, snap.Pending)
	for _, p := range snap.Players {
		if p.Address == s.wallet.Address() {
			fmt.Fprintf(s.out, "  Баланс: %d монет  ·  Предметов: %d\n", p.Balance, len(p.Items))
			return nil
		}
	}
	return errors.New("аккаунт ещё не создан: передайте администратору свой адрес для выдачи набора")
}

func (s *shell) command(cmd string, args []string) error {
	if len(args) > 0 && cmd != "send" && cmd != "node" {
		return errors.New("лишние аргументы, см. help")
	}
	switch cmd {
	case "help", "?":
		fmt.Fprintln(s.out, help)
	case "address":
		fmt.Fprintln(s.out, s.wallet.Address())
	case "status":
		return s.status()
	case "node":
		id, err := strconv.Atoi(strings.Join(args, " "))
		if err != nil || id < 1 || id > 4 {
			return errors.New("пример: node 2")
		}
		s.api = fmt.Sprintf("http://127.0.0.1:%d", 8079+id)
		s.node = client.New(s.api)
		return s.status()
	case "balance", "inventory":
		p, err := s.node.Player(s.wallet.Address())
		if err != nil {
			return err
		}
		if cmd == "balance" {
			fmt.Fprintf(s.out, "  Баланс: %d монет\n", p.Balance)
		} else {
			s.inventory(p)
		}
	case "players":
		snap, err := s.node.Snapshot()
		if err != nil {
			return err
		}
		s.loadNames()
		for _, p := range snap.Players {
			name := s.label(p.Address)
			if p.Address == s.wallet.Address() {
				name += " (вы)"
			}
			fmt.Fprintf(s.out, "  %-18s %s\n", name, p.Address)
		}
	case "send":
		return s.send(args)
	case "history":
		return s.history()
	default:
		return errors.New("неизвестная команда, введите help")
	}
	return nil
}

func (s *shell) inventory(p client.Player) {
	if len(p.Items) == 0 {
		fmt.Fprintln(s.out, "  Инвентарь пуст")
	}
	for i, item := range p.Items {
		fmt.Fprintf(s.out, "  %d  %s  [%s]\n", i+1, item.Name, item.ID)
	}
}

func (s *shell) history() error {
	block, err := s.node.Tip()
	if err != nil {
		return err
	}
	s.loadNames()
	me := s.wallet.Address()
	found := false
	for block.Header.Height > 0 {
		for i := len(block.Transactions) - 1; i >= 0; i-- {
			tx := block.Transactions[i]
			if tx == nil || (tx.From != me && tx.To != me) {
				continue
			}
			found = true
			direction := "→ " + s.label(tx.To)
			if tx.Type == "grant" {
				direction = "← Стартовый набор"
			} else if tx.To == me {
				direction = "← " + s.label(tx.From)
			}
			fmt.Fprintf(s.out, "  #%d  %s  ·  %d монет  %s  [%s]\n", block.Header.Height, direction, tx.Amount, tx.ItemID, s.label(tx.ID))
		}
		if block.Header.Height == 1 {
			break
		}
		parent, err := s.node.Block(block.Header.PrevHash)
		if err != nil {
			return err
		}
		if parent.Hash != block.Header.PrevHash || parent.Header.Height != block.Header.Height-1 {
			return errors.New("нода вернула неверный предыдущий блок")
		}
		block = parent
	}
	if !found {
		fmt.Fprintln(s.out, "  Подтверждённых операций пока нет")
	}
	return nil
}
