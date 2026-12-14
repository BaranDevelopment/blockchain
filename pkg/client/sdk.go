package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"blockchain/internal/core"
	"blockchain/internal/crypto"
)

type Wallet = crypto.Wallet
type Block = core.Block
type Player struct {
	core.Account
	Items []core.Item
}

type Snapshot struct {
	Players []struct {
		Address string
		Player
	}
	Blocks  []Block
	Pending int
}

func NewWallet() (*Wallet, error)             { return crypto.NewWallet() }
func LoadWallet(path string) (*Wallet, error) { return crypto.LoadWallet(path) }

type Client struct {
	base string
	http *http.Client
}

func New(base string) *Client {
	return &Client{strings.TrimRight(base, "/"), &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) request(method, path string, body io.Reader, result any) error {
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("%s: %s", resp.Status, bytes.TrimSpace(msg))
	}
	// Снимок содержит до восьми блоков по 1 МиБ и список игроков.
	return json.NewDecoder(io.LimitReader(resp.Body, 10<<20)).Decode(result)
}

func (c *Client) Player(address string) (Player, error) {
	var p Player
	err := c.request("GET", "/players/"+url.PathEscape(address), nil, &p)
	return p, err
}

func (c *Client) Tip() (Block, error) {
	var b Block
	err := c.request("GET", "/tip", nil, &b)
	return b, err
}

func (c *Client) Snapshot() (Snapshot, error) {
	var s Snapshot
	err := c.request("GET", "/snapshot", nil, &s)
	if err == nil && len(s.Blocks) == 0 {
		return s, fmt.Errorf("empty chain snapshot")
	}
	return s, err
}

func (c *Client) Block(hash string) (Block, error) {
	var b Block
	err := c.request("GET", "/blocks/"+url.PathEscape(hash), nil, &b)
	return b, err
}

func (c *Client) submit(tx *core.Transaction) (string, error) {
	data, err := json.Marshal(tx)
	if err != nil {
		return "", err
	}
	var result struct{ ID string }
	err = c.request("POST", "/transactions", bytes.NewReader(data), &result)
	return result.ID, err
}

func (c *Client) Transfer(w *Wallet, to, item string, amount uint64) (string, error) {
	p, err := c.Player(w.Address())
	if err != nil {
		return "", err
	}
	return c.submit(core.NewTransfer(w, to, item, amount, p.Nonce))
}

func (c *Client) Grant(w *Wallet, to string) (string, error) {
	return c.submit(core.NewGrant(w, to))
}
