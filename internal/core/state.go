package core

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
)

type Account struct {
	Balance uint64
	Nonce   uint64 // номер следующей транзакции отправителя
}

type Item struct {
	ID    string
	Name  string
	Owner string
}

// State хранит состояние одной ветки. Владельца предмета учитываем только в items.
type State struct {
	issuer   string
	accounts map[string]Account
	items    map[string]Item
}

func NewState(accounts map[string]Account, items []Item) (*State, error) {
	s := &State{
		accounts: make(map[string]Account, len(accounts)),
		items:    make(map[string]Item, len(items)),
	}
	for address, account := range accounts {
		if address == "" {
			return nil, errors.New("empty account address")
		}
		s.accounts[address] = account
	}
	for _, item := range items {
		if item.ID == "" {
			return nil, errors.New("empty item ID")
		}
		if _, exists := s.items[item.ID]; exists {
			return nil, fmt.Errorf("duplicate item ID %q", item.ID)
		}
		if _, exists := s.accounts[item.Owner]; !exists {
			return nil, fmt.Errorf("unknown owner for item %q", item.ID)
		}
		s.items[item.ID] = item
	}
	return s, nil
}

func (s *State) Clone() *State {
	return &State{issuer: s.issuer, accounts: maps.Clone(s.accounts), items: maps.Clone(s.items)}
}

func (s *State) Account(address string) (Account, bool) {
	account, ok := s.accounts[address]
	return account, ok
}

func (s *State) Addresses() []string {
	return slices.Sorted(maps.Keys(s.accounts))
}

func (s *State) Item(id string) (Item, bool) {
	item, ok := s.items[id]
	return item, ok
}

func (s *State) Inventory(address string) []Item {
	items := make([]Item, 0)
	for _, item := range s.items {
		if item.Owner == address {
			items = append(items, item)
		}
	}
	slices.SortFunc(items, func(a, b Item) int { return cmp.Compare(a.ID, b.ID) })
	return items
}
