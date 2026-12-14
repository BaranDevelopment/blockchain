package client

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"blockchain/internal/api"
	"blockchain/internal/core"
	"blockchain/internal/node"
	"github.com/stretchr/testify/require"
)

func TestSDK(t *testing.T) {
	path := filepath.Join(t.TempDir(), "admin.wallet")
	require.NoError(t, os.WriteFile(path, bytes.Repeat([]byte{4}, 32), 0600))
	admin, err := LoadWallet(path)
	require.NoError(t, err)
	require.Equal(t, core.Issuer, admin.Address())
	n, err := node.Open(filepath.Join(t.TempDir(), "db"))
	require.NoError(t, err)
	defer n.Close()
	server := httptest.NewServer(api.Handler(n, nil, nil))
	defer server.Close()
	c := New(server.URL)
	a, err := c.Player(core.Alice)
	require.NoError(t, err)
	require.Equal(t, uint64(1000), a.Balance)
	newPlayer, err := NewWallet()
	require.NoError(t, err)
	_, err = c.Grant(newPlayer, newPlayer.Address())
	require.Error(t, err)
	id, err := c.Grant(admin, newPlayer.Address())
	require.NoError(t, err)
	require.Len(t, id, 64)
	_, err = c.Grant(admin, newPlayer.Address())
	require.Error(t, err)
}
