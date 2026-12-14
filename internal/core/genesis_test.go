package core

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGenesis(t *testing.T) {
	b, s := Genesis()
	require.Equal(t, "0000a0bc6a927a2a2c0bcd32b0bda7d443b56bf291ed460a12846fc2a454058a", b.Hash)
	for _, address := range []string{Alice, Bob, Charlie} {
		require.Equal(t, Account{Balance: 1000}, s.accounts[address])
		require.Len(t, s.Inventory(address), 1)
	}
}
