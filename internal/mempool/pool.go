package mempool

import (
	"blockchain/internal/core"
	"errors"
)

// Доступ под блокировкой ноды. При нулевой комиссии сохраняем порядок
// поступления, чтобы не переставить зависимые переводы.
type Mempool struct {
	txs     []*core.Transaction
	pending *core.State
}

func (m *Mempool) Len() int { return len(m.txs) }

func NewMempool(s *core.State) *Mempool {
	return &Mempool{pending: s.Clone()}
}

func (m *Mempool) Add(tx *core.Transaction) error {
	if len(m.txs) >= 1000 {
		return errors.New("mempool full")
	}
	if err := m.pending.ApplyTransaction(tx); err != nil {
		return err
	}
	m.txs = append(m.txs, tx.Clone())
	return nil
}

func (m *Mempool) SelectForBlock() []*core.Transaction {
	txs := make([]*core.Transaction, min(len(m.txs), core.MaxTransactions))
	for i := range txs {
		txs[i] = m.txs[i].Clone()
	}
	return txs
}

func (m *Mempool) Recheck(s *core.State, detached []*core.Transaction) {
	old := m.txs
	m.txs = nil
	m.pending = s.Clone()
	// Уже подтверждённые или конфликтующие операции не пройдут проверку.
	for _, tx := range detached {
		_ = m.Add(tx)
	}
	for _, tx := range old {
		_ = m.Add(tx)
	}
}
