package core

import (
	"encoding/hex"
	"errors"
	"strings"

	"blockchain/internal/crypto"
)

const StarterBalance = 100

// Получатель и есть уникальный номер выдачи: аккаунты никогда не удаляются.
func NewGrant(issuer *crypto.Wallet, to string) *Transaction {
	tx := &Transaction{Type: "grant", From: issuer.Address(), PublicKey: issuer.PublicKey(),
		To: to, ItemID: "starter-" + to, Amount: StarterBalance}
	tx.Signature = issuer.Sign(tx.signingBytes())
	tx.ID = tx.Hash()
	return tx
}

func validAddress(address string) bool {
	_, err := hex.DecodeString(address)
	return err == nil && len(address) == 64 && strings.ToLower(address) == address
}

func (s *State) applyGrant(tx *Transaction) error {
	if tx.From != s.issuer || tx.Amount != StarterBalance || tx.ItemID != "starter-"+tx.To || tx.Nonce != 0 {
		return errors.New("invalid starter grant")
	}
	if !validAddress(tx.To) || tx.To == s.issuer {
		return errors.New("invalid player address")
	}
	if _, ok := s.Account(tx.To); ok {
		return errors.New("player already exists")
	}
	if _, ok := s.Item(tx.ItemID); ok {
		return errors.New("starter item already exists")
	}
	s.accounts[tx.To] = Account{Balance: StarterBalance}
	s.items[tx.ItemID] = Item{ID: tx.ItemID, Name: "Starter Sword", Owner: tx.To}
	return nil
}
