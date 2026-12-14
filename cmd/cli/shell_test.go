package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"blockchain/internal/api"
	"blockchain/internal/core"
	"blockchain/internal/node"
	"github.com/stretchr/testify/require"
)

func TestPlayerSession(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("alice.wallet", bytes.Repeat([]byte{1}, 32), 0600))
	require.NoError(t, os.WriteFile("bob.wallet", bytes.Repeat([]byte{2}, 32), 0600))
	n, err := node.Open("game.db")
	require.NoError(t, err)
	defer n.Close()
	srv := httptest.NewServer(api.Handler(n, nil, nil))
	defer srv.Close()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- n.Run(ctx, nil) }()
	defer func() { cancel(); require.NoError(t, <-done) }()

	session := func(file, input string) string {
		t.Helper()
		var out bytes.Buffer
		require.NoError(t, runShell(file, srv.URL, strings.NewReader(input), &out))
		return out.String()
	}
	// Отмена и ошибочные команды не должны отправить ни одной транзакции.
	out := session("alice.wallet", "send\nBob\n1\n25\nнет\nsend Bob --amount -1\nsend Bob --item item-002\nexit\n")
	require.Contains(t, out, "Отменено")
	require.NotContains(t, out, "Принято в очередь")
	require.Equal(t, uint64(0), n.Tip().Header.Height)

	out = session("", "1\nsend Bob --item item-001 --amount 25\nexit\n")
	require.Contains(t, out, "Принято в очередь")
	require.Eventually(t, func() bool { return n.Tip().Header.Height == 1 }, 30*time.Second, 50*time.Millisecond)
	out = session("bob.wallet", "balance\ninventory\nsend\nAlice\n1\n0\nда\nexit\n")
	require.Contains(t, out, "1025 монет")
	require.Contains(t, out, "Iron Sword")
	require.Contains(t, out, "Принято в очередь")
	require.Eventually(t, func() bool { return n.Tip().Header.Height == 2 }, 30*time.Second, 50*time.Millisecond)
	out = session("alice.wallet", "history\ninventory\nbalance\nexit\n")
	require.Contains(t, out, "#1  → Bob")
	require.Contains(t, out, "#2  ← Bob")
	require.Contains(t, out, "Iron Sword")
	require.Contains(t, out, "975 монет")
	item, _ := n.State().Item("item-001")
	require.Equal(t, core.Alice, item.Owner)
}
