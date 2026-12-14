package core

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestForkChoice(t *testing.T) {
	a := aliceWallet(t)
	g, _ := Genesis()
	x := testBlock(g, NewTransfer(a, Bob, "item-001", 10, 0))
	y := testBlock(g, NewTransfer(a, Charlie, "item-001", 20, 0))
	if Better(y, x) {
		x, y = y, x
	}
	left, right := NewLedger(), NewLedger()
	for _, b := range []*Block{x, y} {
		require.NoError(t, left.Append(b))
	}
	for _, b := range []*Block{y, x} {
		require.NoError(t, right.Append(b))
	}
	require.Equal(t, x, left.LastBlock())
	require.Equal(t, left.LastBlock(), right.LastBlock())
	z := testBlock(y, NewTransfer(a, Bob, "", 5, 1))
	change, err := left.Accept(z, nil)
	require.NoError(t, err)
	require.True(t, change.Main)
	require.Equal(t, x.Transactions, change.Detached)
	require.Equal(t, y.Transactions[0].To, left.State().items["item-001"].Owner)
	require.Equal(t, 995-y.Transactions[0].Amount, left.State().accounts[Alice].Balance)
}
