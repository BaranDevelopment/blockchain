package mempool

import (
	"testing"

	"blockchain/internal/core"
	"blockchain/internal/crypto"
	"github.com/stretchr/testify/require"
)

func TestRecheck(t *testing.T) {
	a, err := crypto.NewWallet()
	require.NoError(t, err)
	s, err := core.NewState(map[string]core.Account{a.Address(): {Balance: 10}, "bob": {}}, nil)
	require.NoError(t, err)
	m := NewMempool(s)
	first := core.NewTransfer(a, "bob", "", 6, 0)
	second := core.NewTransfer(a, "bob", "", 4, 1)
	require.NoError(t, m.Add(first))
	require.Error(t, m.Add(first))
	require.Error(t, m.Add(core.NewTransfer(a, "bob", "", 5, 1)))
	require.NoError(t, m.Add(second))
	confirmed := s.Clone()
	require.NoError(t, confirmed.ApplyTransaction(first))
	m.Recheck(confirmed, nil)
	require.Equal(t, []*core.Transaction{second}, m.SelectForBlock())
	m.Recheck(s, []*core.Transaction{first})
	require.Equal(t, []*core.Transaction{first, second}, m.SelectForBlock())
	require.NoError(t, s.ApplyTransaction(core.NewTransfer(a, "bob", "", 10, 0)))
	m.Recheck(s, nil)
	require.Empty(t, m.SelectForBlock())
}
