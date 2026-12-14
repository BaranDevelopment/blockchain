package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

const (
	Alice   = "34750f98bd59fcfc946da45aaabe933be154a4b5094e1c4abf42866505f3c97e"
	Bob     = "6a3803d5f059902a1c6dafbc9ba4729212f7caac08634cc3ae76b27529f03827"
	Charlie = "b62e867fa2f33afe62d5d6b1642e1621d543307846b2a57b897e710919b76709"
	Issuer  = "c5b940ed3f65c391965de8295fc5d25f474fa57b48d36eb10ad363b8539c1b79"
)

// Вместо транзакций Genesis фиксирует хеш начального распределения.
func Genesis() (*Block, *State) {
	return genesisFor(Issuer)
}

func genesisFor(issuer string) (*Block, *State) {
	allocation := struct {
		Issuer  string
		Balance uint64
		Items   []Item
	}{issuer, 1000, []Item{
		{ID: "item-001", Name: "Iron Sword", Owner: Alice},
		{ID: "item-002", Name: "Wooden Shield", Owner: Bob},
		{ID: "item-003", Name: "Magic Staff", Owner: Charlie},
	}}
	data, _ := json.Marshal(allocation)
	root := sha256.Sum256(data)
	b := &Block{Header: BlockHeader{PrevHash: strings.Repeat("0", 64), MerkleRoot: hex.EncodeToString(root[:]), Timestamp: 1700000000, Nonce: 88553, Difficulty: Difficulty}}
	b.Hash = b.ComputeHash()
	// Для своего администратора все ноды детерминированно находят один Genesis.
	if issuer != Issuer {
		for !HasProof(b.Hash) {
			b.Header.Nonce++
			b.Hash = b.ComputeHash()
		}
	}
	accounts := map[string]Account{}
	for _, item := range allocation.Items {
		accounts[item.Owner] = Account{Balance: allocation.Balance}
	}
	s, err := NewState(accounts, allocation.Items)
	if err != nil || !HasProof(b.Hash) {
		panic("invalid built-in genesis")
	}
	s.issuer = allocation.Issuer
	return b, s
}
