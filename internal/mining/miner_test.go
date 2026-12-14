package mining

import (
	"context"
	"testing"

	"blockchain/internal/core"
	"github.com/stretchr/testify/require"
)

func TestMine(t *testing.T) {
	parent, _ := core.Genesis()
	tx := &core.Transaction{Amount: 1}
	tx.ID = tx.Hash()
	txs := []*core.Transaction{tx}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := Mine(ctx, parent, txs)
	require.ErrorIs(t, err, context.Canceled)
	b, err := Mine(t.Context(), parent, txs)
	require.NoError(t, err)
	require.NoError(t, b.Validate(parent))
}
