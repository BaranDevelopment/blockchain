package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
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

func TestNewPlayerCanSend(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("demo", 0700))
	require.NoError(t, os.WriteFile("demo/admin.wallet", bytes.Repeat([]byte{4}, 32), 0600))
	n, err := node.Open("test.db")
	require.NoError(t, err)
	defer n.Close()
	srv := httptest.NewServer(api.Handler(n, nil, nil))
	defer srv.Close()
	post := func(handle func(http.ResponseWriter, *http.Request, string), body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		handle(res, req, srv.URL)
		return res
	}
	mine := func() {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		require.NoError(t, n.Run(ctx, func(*core.Block) { cancel() }))
		require.ErrorIs(t, ctx.Err(), context.Canceled)
	}
	require.Equal(t, 400, post(register, `{"Name":"../bob"}`).Code)
	require.Equal(t, 400, post(register, `{"Name":"Alice"}`).Code)
	const body = `{"Name":"Саша"}`
	res := post(register, body)
	require.Equal(t, 202, res.Code)
	var p struct{ Address string }
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &p))
	require.Equal(t, "Саша", playerNames()[p.Address])
	mine()
	require.Equal(t, 409, post(register, body).Code)
	items := n.State().Inventory(p.Address)
	require.Len(t, items, 1)
	tx := `{"From":"` + p.Address + `","To":"` + core.Bob + `","Amount":"25","Item":"` + items[0].ID + `"}`
	require.Equal(t, 200, post(send, tx).Code)
	mine()
	account, _ := n.State().Account(p.Address)
	require.Equal(t, uint64(75), account.Balance)
	require.Empty(t, n.State().Inventory(p.Address))
}
