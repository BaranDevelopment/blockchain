package mempool

import (
	"blockchain/internal/core"
	"sync"
)

type Mempool struct {
	mu  sync.RWMutex
	txs map[string]*core.Transaction
}

func NewMempool() *Mempool {
	return &Mempool{txs: make(map[string]*core.Transaction)}
}

func (m *Mempool) Add(tx *core.Transaction) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.txs[tx.ID] = tx
}

func (m *Mempool) Remove(ids []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range ids {
		delete(m.txs, id)
	}
}

// Выбор транзакций с наибольшей комиссией (упрощённо)
func (m *Mempool) SelectForBlock(maxCount int) []*core.Transaction {
	m.mu.RLock()
	defer m.mu.RUnlock()
	all := make([]*core.Transaction, 0, len(m.txs))
	for _, tx := range m.txs {
		all = append(all, tx)
	}
	// сортировка по комиссии убыванию
	for i := 0; i < len(all); i++ {
		for j := i + 1; j < len(all); j++ {
			if all[j].Fee > all[i].Fee {
				all[i], all[j] = all[j], all[i]
			}
		}
	}
	if len(all) > maxCount {
		all = all[:maxCount]
	}
	return all
}
