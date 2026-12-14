package core

import (
	"errors"
	"slices"
)

var ErrUnknownParent = errors.New("unknown parent")
var ErrKnownBlock = errors.New("block already known")

// Доступ к Ledger сериализует нода. Наружу выдаются только снимки.
type Ledger struct {
	initial *State
	blocks  map[string]*Block
	tip     *Block
	state   *State
}

func NewLedger() *Ledger {
	l, _ := NewLedgerFor(Issuer)
	return l
}

func NewLedgerFor(issuer string) (*Ledger, error) {
	if !validAddress(issuer) || issuer == Alice || issuer == Bob || issuer == Charlie {
		return nil, errors.New("invalid issuer address")
	}
	b, s := genesisFor(issuer)
	return &Ledger{blocks: map[string]*Block{b.Hash: b}, tip: b, state: s, initial: s}, nil
}

func (l *Ledger) LastBlock() *Block { return l.tip.Clone() }
func (l *Ledger) At(height uint64) *Block {
	if height > l.tip.Header.Height {
		return nil
	}
	b := l.tip
	for b.Header.Height > height {
		b = l.blocks[b.Header.PrevHash]
	}
	return b.Clone()
}
func (l *Ledger) State() *State { return l.state.Clone() }

func (l *Ledger) Append(b *Block) error {
	_, err := l.Accept(b, nil)
	return err
}

func (l *Ledger) Block(hash string) *Block {
	if b := l.blocks[hash]; b != nil {
		return b.Clone()
	}
	return nil
}

// При фиксированной цели каждый блок даёт одинаковую работу.
func Better(a, b *Block) bool {
	return a.Header.Height > b.Header.Height || (a.Header.Height == b.Header.Height && a.Hash < b.Hash)
}

type Change struct {
	Main     bool
	Detached []*Transaction
}

func (l *Ledger) path(b *Block) []*Block {
	var path []*Block
	for b.Header.Height > 0 {
		path = append(path, b)
		b = l.blocks[b.Header.PrevHash]
	}
	slices.Reverse(path)
	return path
}

// При обычном продлении используем готовое состояние. Боковую ветку
// восстанавливаем из уже проверенных блоков, не храня снимок на каждую высоту.
func (l *Ledger) stateAt(parent *Block) (*State, error) {
	if parent == l.tip {
		return l.state, nil
	}
	s := l.initial.Clone()
	for _, b := range l.path(parent) {
		for _, tx := range b.Transactions {
			if err := s.ApplyTransaction(tx); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

// persist вызывается после всех проверок, но до изменения памяти.
func (l *Ledger) Accept(b *Block, persist func(*Block) error) (Change, error) {
	if b == nil {
		return Change{}, errors.New("nil block")
	}
	if l.blocks[b.Hash] != nil {
		return Change{}, ErrKnownBlock
	}
	parent := l.blocks[b.Header.PrevHash]
	if parent == nil {
		return Change{}, ErrUnknownParent
	}
	if err := b.Validate(parent); err != nil {
		return Change{}, err
	}
	base, err := l.stateAt(parent)
	if err != nil {
		return Change{}, err
	}
	next, err := base.applyTransactions(b)
	if err != nil {
		return Change{}, err
	}
	if persist != nil {
		if err := persist(b); err != nil {
			return Change{}, err
		}
	}
	b = b.Clone()
	l.blocks[b.Hash] = b
	if !Better(b, l.tip) {
		return Change{}, nil
	}
	change := Change{Main: true}
	if parent != l.tip {
		old, newPath := l.path(l.tip), l.path(b)
		for i, block := range old {
			if block != newPath[i] {
				change.Detached = append(change.Detached, block.Clone().Transactions...)
			}
		}
	}
	l.tip, l.state = b, next
	return change, nil
}
