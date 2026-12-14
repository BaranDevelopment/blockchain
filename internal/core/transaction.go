package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"unicode/utf8"

	"blockchain/internal/crypto"
)

type Transaction struct {
	Type      string
	ID        string
	From      string
	To        string
	ItemID    string // пустая строка — перевод только монет
	Amount    uint64
	Nonce     uint64
	Fee       uint64 // зарезервировано, пока всегда 0
	PublicKey []byte
	Signature []byte
}

func NewTransfer(wallet *crypto.Wallet, to, itemID string, amount, nonce uint64) *Transaction {
	tx := &Transaction{
		Type: "transfer",
		From: wallet.Address(), To: to, ItemID: itemID,
		Amount: amount, Nonce: nonce, PublicKey: wallet.PublicKey(),
	}
	tx.Signature = wallet.Sign(tx.signingBytes())
	tx.ID = tx.Hash()
	return tx
}

// Подписываем копию без подписи и ID. Префикс задаёт сеть и версию формата.
func (tx Transaction) signingBytes() []byte {
	tx.ID = ""
	tx.Signature = nil
	data, _ := json.Marshal(tx)
	return append([]byte("game-chain/v1:"), data...)
}

func (tx Transaction) Hash() string {
	tx.ID = ""
	data, _ := json.Marshal(tx)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func (s *State) ApplyTransaction(tx *Transaction) error {
	if tx == nil || !utf8.ValidString(tx.ItemID) || !utf8.ValidString(tx.To) || tx.ID != tx.Hash() {
		return errors.New("invalid transaction")
	}
	if data, _ := json.Marshal(tx); len(data) > MaxTxSize {
		return errors.New("transaction too large")
	}
	if !crypto.Verify(tx.From, tx.PublicKey, tx.signingBytes(), tx.Signature) {
		return errors.New("invalid transaction signature")
	}
	if tx.Fee != 0 {
		return errors.New("fee must be zero")
	}
	switch tx.Type {
	case "grant":
		return s.applyGrant(tx)
	case "transfer":
	default:
		return errors.New("unknown transaction type")
	}
	if tx.From == tx.To || (tx.ItemID == "" && tx.Amount == 0) {
		return errors.New("self-transfer or empty transfer")
	}
	from, senderExists := s.Account(tx.From)
	to, recipientExists := s.Account(tx.To)
	if !senderExists || !recipientExists {
		return errors.New("unknown sender or recipient")
	}
	if tx.Nonce != from.Nonce || from.Nonce == math.MaxUint64 {
		return errors.New("invalid nonce")
	}
	if from.Balance < tx.Amount {
		return errors.New("insufficient balance")
	}
	if to.Balance > math.MaxUint64-tx.Amount {
		return errors.New("recipient balance overflow")
	}
	if tx.ItemID != "" {
		item, ok := s.Item(tx.ItemID)
		if !ok || item.Owner != tx.From {
			return errors.New("sender does not own item")
		}
		item.Owner = tx.To
		s.items[tx.ItemID] = item
	}
	from.Balance -= tx.Amount
	from.Nonce++
	to.Balance += tx.Amount
	s.accounts[tx.From] = from
	s.accounts[tx.To] = to
	return nil
}
