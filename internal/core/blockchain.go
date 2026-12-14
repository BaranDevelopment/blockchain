package core

import "fmt"

// Состояние родителя остаётся неизменным даже при ошибке в последней транзакции.
func (s *State) ApplyBlock(parent, b *Block) (*State, error) {
	if err := b.Validate(parent); err != nil {
		return nil, err
	}
	next := s.Clone()
	for i, tx := range b.Transactions {
		if err := next.ApplyTransaction(tx); err != nil {
			return nil, fmt.Errorf("transaction %d: %w", i, err)
		}
	}
	return next, nil
}
