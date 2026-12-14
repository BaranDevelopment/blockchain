package core

// Доступ к Ledger сериализует нода. Наружу выдаются только снимки.
type Ledger struct {
	blocks map[string]*Block
	tip    *Block
	state  *State
}

func NewLedger() *Ledger {
	b, s := Genesis()
	return &Ledger{blocks: map[string]*Block{b.Hash: b}, tip: b, state: s}
}

func (l *Ledger) LastBlock() *Block { return l.tip.Clone() }
func (l *Ledger) State() *State     { return l.state.Clone() }

func (l *Ledger) Append(b *Block) error {
	next, err := l.state.ApplyBlock(l.tip, b)
	if err != nil {
		return err
	}
	l.tip = b.Clone()
	l.blocks[b.Hash] = l.tip
	l.state = next
	return nil
}
