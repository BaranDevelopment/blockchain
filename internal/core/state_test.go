package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStateIsolatesBranches(t *testing.T) {
	accounts := map[string]Account{"alice": {Balance: 100}, "bob": {}}
	items := []Item{
		{ID: "3", Name: "Staff", Owner: "alice"},
		{ID: "2", Name: "Shield", Owner: "bob"},
		{ID: "1", Name: "Sword", Owner: "alice"},
	}
	state, err := NewState(accounts, items)
	require.NoError(t, err)
	delete(accounts, "alice")
	require.Equal(t, []Item{items[2], items[0]}, state.Inventory("alice"))

	branch := state.Clone()
	branch.accounts["alice"] = Account{Balance: 80, Nonce: 1}
	branch.items["1"] = Item{ID: "1", Name: "Sword", Owner: "bob"}

	account, ok := state.Account("alice")
	require.True(t, ok)
	require.Equal(t, Account{Balance: 100}, account)
	item, ok := state.Item("1")
	require.True(t, ok)
	require.Equal(t, items[2], item)
	require.Equal(t, []Item{items[1]}, state.Inventory("bob"))
	require.Len(t, branch.Inventory("bob"), 2)
}

func TestNewStateRejectsInvalidOwnership(t *testing.T) {
	accounts := map[string]Account{"alice": {}, "bob": {}}
	for name, items := range map[string][]Item{
		"missing ID":    {{Owner: "alice"}},
		"unknown owner": {{ID: "1", Owner: "charlie"}},
		"two owners":    {{ID: "1", Owner: "alice"}, {ID: "1", Owner: "bob"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewState(accounts, items)
			require.Error(t, err)
		})
	}
}
