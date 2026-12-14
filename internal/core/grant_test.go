package core

import (
	"blockchain/internal/crypto"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGrant(t *testing.T) {
	s, alice, bob := transferSetup(t)
	admin, err := crypto.NewWallet()
	require.NoError(t, err)
	s.issuer = admin.Address()
	player, err := crypto.NewWallet()
	require.NoError(t, err)
	to := player.Address()
	require.Error(t, s.ApplyTransaction(NewGrant(alice, to)))
	require.Error(t, s.ApplyTransaction(NewGrant(admin, bob.Address())))
	require.Error(t, s.ApplyTransaction(NewGrant(admin, "bad")))
	tx := NewGrant(admin, to)
	require.NoError(t, s.ApplyTransaction(tx))
	require.Equal(t, uint64(100), s.accounts[to].Balance)
	require.Len(t, s.Inventory(to), 1)
	require.NoError(t, s.ApplyTransaction(NewTransfer(player, alice.Address(), tx.ItemID, 100, 0)))
	require.Error(t, s.ApplyTransaction(tx))
	require.Empty(t, s.Inventory(to))
}
