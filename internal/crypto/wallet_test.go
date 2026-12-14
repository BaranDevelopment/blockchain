package crypto

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWalletSignature(t *testing.T) {
	alice, err := NewWallet()
	require.NoError(t, err)
	bob, err := NewWallet()
	require.NoError(t, err)

	data := []byte("send 10 coins")
	signature := alice.Sign(data)
	key := alice.PublicKey()
	require.True(t, Verify(alice.Address(), key, data, signature))
	require.False(t, Verify(alice.Address(), key, []byte("send 100 coins"), signature))
	require.False(t, Verify(alice.Address(), bob.PublicKey(), data, bob.Sign(data)))
	require.False(t, Verify(alice.Address(), key, data, bob.Sign(data)))
	require.False(t, Verify(alice.Address(), nil, data, signature))
}

func TestWalletSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alice.wallet")
	alice, err := NewWallet()
	require.NoError(t, err)
	require.NoError(t, alice.Save(path))
	require.ErrorIs(t, alice.Save(path), os.ErrExist)

	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())

	loaded, err := LoadWallet(path)
	require.NoError(t, err)
	data := []byte("send sword")
	require.True(t, Verify(alice.Address(), alice.PublicKey(), data, loaded.Sign(data)))

	require.NoError(t, os.Truncate(path, 10))
	_, err = LoadWallet(path)
	require.Error(t, err)
}
