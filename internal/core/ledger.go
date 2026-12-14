package core

import (
	"fmt"
	"sync"
)

type Ledger struct {
	mu     sync.RWMutex
	Blocks []*Block
}

func NewLedger() *Ledger {
	l := &Ledger{}
	genesis, _ := Genesis()
	l.Blocks = append(l.Blocks, genesis)
	return l
}

func (l *Ledger) LastBlock() *Block {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.Blocks[len(l.Blocks)-1]
}

func (l *Ledger) Append(b *Block) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	last := l.Blocks[len(l.Blocks)-1]
	if b.Header.PrevHash != last.Hash {
		return fmt.Errorf("prev hash mismatch")
	}
	l.Blocks = append(l.Blocks, b)
	return nil
}
