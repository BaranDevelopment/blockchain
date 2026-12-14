package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

type TxInput struct {
	PrevTxID  string
	PrevIndex uint32
	Signature string // подпись отправителя
	PubKey    string // открытый ключ отправителя
}

type TxOutput struct {
	Value     uint64
	Recipient string // адрес получателя (хеш открытого ключа)
}

type Transaction struct {
	ID        string
	Inputs    []TxInput
	Outputs   []TxOutput
	Timestamp int64
	Fee       uint64 // комиссия
}

func (tx *Transaction) Hash() string {
	data, _ := json.Marshal(struct {
		Inputs    []TxInput
		Outputs   []TxOutput
		Timestamp int64
	}{tx.Inputs, tx.Outputs, tx.Timestamp})
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
