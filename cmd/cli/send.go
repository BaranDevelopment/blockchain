package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"blockchain/internal/core"
	"blockchain/pkg/client"
)

func (s *shell) recipient(input string, others []string) (string, error) {
	if input == "" {
		for i, addr := range others {
			fmt.Fprintf(s.out, "  %d  %s  %s\n", i+1, s.label(addr), addr)
		}
		input = s.ask("Получатель (номер, имя или адрес; Enter — отмена): ")
		if input == "" {
			return "", nil
		}
		if n, err := strconv.Atoi(input); err == nil && n > 0 && n <= len(others) {
			return others[n-1], nil
		}
	}
	var to string
	for _, addr := range others {
		if addr == input || strings.EqualFold(s.names[addr], input) {
			if to != "" {
				return "", errors.New("имя неоднозначно, укажите полный адрес")
			}
			to = addr
		}
	}
	if to == "" {
		return "", errors.New("выберите другого игрока из списка players")
	}
	return to, nil
}

func (s *shell) send(args []string) error {
	var recipient, item string
	value := "0"
	guided := len(args) < 2
	if len(args) > 0 {
		recipient = args[0]
	}
	if !guided {
		flags := flag.NewFlagSet("send", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		flags.StringVar(&item, "item", "", "")
		flags.StringVar(&value, "amount", "0", "")
		if flags.Parse(args[1:]) != nil || flags.NArg() != 0 {
			return errors.New("пример: send Bob --item item-001 --amount 25")
		}
	}
	snap, err := s.node.Snapshot()
	if err != nil {
		return err
	}
	s.loadNames()
	var me *client.Player
	var others []string
	for i, p := range snap.Players {
		if p.Address == s.wallet.Address() {
			me = &snap.Players[i].Player
		} else {
			others = append(others, p.Address)
		}
	}
	if me == nil {
		return errors.New("сначала получите стартовый набор")
	}
	to, err := s.recipient(recipient, others)
	if err != nil || to == "" {
		return err
	}
	if guided {
		if len(me.Items) > 0 {
			s.inventory(*me)
			item = s.ask("Предмет (номер или ID; Enter — только монеты): ")
			if n, err := strconv.Atoi(item); err == nil && n > 0 && n <= len(me.Items) {
				item = me.Items[n-1].ID
			}
		}
		value = s.ask(fmt.Sprintf("Монеты (0–%d; Enter — отмена): ", me.Balance))
		if value == "" {
			return nil
		}
	}
	amount, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return errors.New("введите целое число монет")
	}
	if amount == 0 && item == "" {
		return errors.New("укажите предмет или положительную сумму")
	}
	if amount > me.Balance {
		return errors.New("недостаточно монет")
	}
	if item != "" && !slices.ContainsFunc(me.Items, func(i core.Item) bool { return i.ID == item }) {
		return errors.New("такого предмета нет в инвентаре")
	}
	fmt.Fprintf(s.out, "  → %s  ·  %d монет  %s\n", s.label(to), amount, item)
	if guided {
		switch strings.ToLower(s.ask("Отправить? [да/нет] ")) {
		case "д", "да", "y", "yes":
		default:
			fmt.Fprintln(s.out, "  Отменено")
			return nil
		}
	}
	id, err := s.node.Transfer(s.wallet, to, item, amount)
	if err != nil {
		return err
	}
	fmt.Fprintln(s.out, "  Принято в очередь:", id)
	s.waitForBlock(id)
	return nil
}

func (s *shell) waitForBlock(id string) {
	// Принятие в mempool ещё не означает включение в основную цепочку.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(250 * time.Millisecond)
		current, err := s.node.Snapshot()
		if err != nil {
			break
		}
		for _, b := range current.Blocks {
			for _, tx := range b.Transactions {
				if tx != nil && tx.ID == id {
					fmt.Fprintf(s.out, "  ✓ Подтверждено в блоке #%d\n", b.Header.Height)
					return
				}
			}
		}
	}
	fmt.Fprintln(s.out, "  Подтверждение пока не получено. Проверьте history.")
}
