package core

import (
	"math"
	"testing"

	"blockchain/internal/crypto"

	"github.com/stretchr/testify/require"
)

func transferSetup(t *testing.T) (*State, *crypto.Wallet, *crypto.Wallet) {
	t.Helper()
	alice, err := crypto.NewWallet()
	require.NoError(t, err)
	bob, err := crypto.NewWallet()
	require.NoError(t, err)
	state, err := NewState(map[string]Account{
		alice.Address(): {Balance: 100},
		bob.Address():   {Balance: 10},
	}, []Item{
		{ID: "sword", Owner: alice.Address()},
		{ID: "shield", Owner: bob.Address()},
	})
	require.NoError(t, err)
	return state, alice, bob
}

func TestTransfers(t *testing.T) {
	s, alice, bob := transferSetup(t)
	a, b := alice.Address(), bob.Address()
	require.NoError(t, s.ApplyTransaction(NewTransfer(alice, b, "", 20, 0)))
	require.Equal(t, Account{Balance: 80, Nonce: 1}, s.accounts[a])
	require.Equal(t, Account{Balance: 30}, s.accounts[b])
	require.Equal(t, a, s.items["sword"].Owner)

	require.NoError(t, s.ApplyTransaction(NewTransfer(alice, b, "sword", 0, 1)))
	require.Equal(t, b, s.items["sword"].Owner)
	require.Equal(t, Account{Balance: 80, Nonce: 2}, s.accounts[a])

	tx := NewTransfer(bob, a, "shield", 10, 0)
	require.NoError(t, s.ApplyTransaction(tx))
	require.Equal(t, a, s.items["shield"].Owner)
	require.Equal(t, Account{Balance: 90, Nonce: 2}, s.accounts[a])
	require.Equal(t, Account{Balance: 20, Nonce: 1}, s.accounts[b])

	after := s.Clone()
	require.Error(t, s.ApplyTransaction(tx))
	require.Error(t, s.ApplyTransaction(NewTransfer(bob, a, "", 1, 0)))
	require.Equal(t, after, s)
}

func TestInvalidTransfersLeaveStateIntact(t *testing.T) {
	s, alice, bob := transferSetup(t)
	a, b := alice.Address(), bob.Address()
	tampered := NewTransfer(alice, b, "sword", 5, 0)
	tampered.Amount++
	tampered.ID = tampered.Hash()
	forged := NewTransfer(bob, b, "sword", 5, 0)
	forged.From = a
	forged.Signature = bob.Sign(forged.signingBytes())
	forged.ID = forged.Hash()
	fee := NewTransfer(alice, b, "", 1, 0)
	fee.Fee = 1
	fee.Signature = alice.Sign(fee.signingBytes())
	fee.ID = fee.Hash()
	badID := NewTransfer(alice, b, "", 1, 0)
	badID.ID = "bad"

	for name, tx := range map[string]*Transaction{
		"nil":            nil,
		"invalid ID":     badID,
		"changed amount": tampered,
		"wrong key":      forged,
		"nonzero fee":    fee,
		"empty":          NewTransfer(alice, b, "", 0, 0),
		"self":           NewTransfer(alice, a, "", 1, 0),
		"unknown player": NewTransfer(alice, "unknown", "", 1, 0),
		"unknown item":   NewTransfer(alice, b, "unknown", 1, 0),
		"wrong owner":    NewTransfer(alice, b, "shield", 10, 0),
		"low balance":    NewTransfer(alice, b, "sword", 101, 0),
		"future nonce":   NewTransfer(alice, b, "", 10, 1),
	} {
		t.Run(name, func(t *testing.T) {
			before := s.Clone()
			require.Error(t, s.ApplyTransaction(tx))
			require.Equal(t, before, s)
		})
	}
}

func TestTransferOverflow(t *testing.T) {
	s, alice, bob := transferSetup(t)
	s.accounts[bob.Address()] = Account{Balance: math.MaxUint64}
	before := s.Clone()
	require.Error(t, s.ApplyTransaction(NewTransfer(alice, bob.Address(), "sword", 1, 0)))
	require.Equal(t, before, s)

	s.accounts[alice.Address()] = Account{Nonce: math.MaxUint64}
	before = s.Clone()
	require.Error(t, s.ApplyTransaction(NewTransfer(alice, bob.Address(), "sword", 0, math.MaxUint64)))
	require.Equal(t, before, s)
}
