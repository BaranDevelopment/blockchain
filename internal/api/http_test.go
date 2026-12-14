package api

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"blockchain/internal/core"
	"blockchain/internal/node"
	"github.com/stretchr/testify/require"
)

func TestAPI(t *testing.T) {
	n, err := node.Open(filepath.Join(t.TempDir(), "chain.db"))
	require.NoError(t, err)
	defer n.Close()
	h := Handler(n, nil, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/players/"+core.Alice, nil))
	require.Equal(t, 200, w.Code)
	require.Contains(t, w.Body.String(), "item-001")
	for _, bad := range []string{"{}", "{}{}", "null", strings.Repeat(" ", core.MaxTxSize) + "{}"} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/transactions", strings.NewReader(bad)))
		require.Equal(t, 400, w.Code)
	}
}
