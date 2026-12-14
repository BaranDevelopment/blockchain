package node

import (
	"context"
	"errors"
	"sync"

	"blockchain/internal/core"
	"blockchain/internal/mempool"
	"blockchain/internal/mining"
	"blockchain/internal/storage"
)

type Node struct {
	mu           sync.Mutex
	ledger       *core.Ledger
	pool         *mempool.Mempool
	db           *storage.Store
	wake         chan struct{}
	cancelMining context.CancelFunc
}

func Open(path string) (*Node, error) {
	return OpenFor(path, core.Issuer)
}

func OpenFor(path, issuer string) (*Node, error) {
	db, l, err := storage.OpenFor(path, issuer)
	if err != nil {
		return nil, err
	}
	return &Node{ledger: l, db: db, pool: mempool.NewMempool(l.State()), wake: make(chan struct{}, 1)}, nil
}

func (n *Node) Close() error { return n.db.Close() }

func (n *Node) Tip() *core.Block {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.ledger.LastBlock()
}

func (n *Node) Block(hash string) *core.Block {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.ledger.Block(hash)
}

func (n *Node) At(height uint64) *core.Block {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.ledger.At(height)
}

func (n *Node) State() *core.State {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.ledger.State()
}

// Состояние, очередь и последние блоки относятся к одной вершине.
func (n *Node) Snapshot() (*core.State, int, []*core.Block) {
	n.mu.Lock()
	defer n.mu.Unlock()
	blocks := []*core.Block{n.ledger.LastBlock()}
	for len(blocks) < 8 && blocks[len(blocks)-1].Header.Height > 0 {
		blocks = append(blocks, n.ledger.Block(blocks[len(blocks)-1].Header.PrevHash))
	}
	return n.ledger.State(), n.pool.Len(), blocks
}

func (n *Node) notify() {
	select {
	case n.wake <- struct{}{}:
	default:
	}
}

func (n *Node) Submit(tx *core.Transaction) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := n.pool.Add(tx); err != nil {
		return err
	}
	n.notify()
	return nil
}

func (n *Node) Accept(b *core.Block) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.accept(b)
}

func (n *Node) accept(b *core.Block) error {
	change, err := n.ledger.Accept(b, n.db.Save)
	if err != nil {
		return err
	}
	if change.Main {
		if n.cancelMining != nil {
			n.cancelMining()
		}
		n.pool.Recheck(n.ledger.State(), change.Detached)
		n.notify()
	}
	return nil
}

func (n *Node) Run(ctx context.Context, publish func(*core.Block)) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-n.wake:
		}
		n.mu.Lock()
		txs := n.pool.SelectForBlock()
		if len(txs) == 0 {
			n.mu.Unlock()
			continue
		}
		parent := n.ledger.LastBlock()
		job, cancel := context.WithCancel(ctx)
		n.cancelMining = cancel
		n.mu.Unlock()

		b, err := mining.Mine(job, parent, txs)
		cancel()
		if errors.Is(err, context.Canceled) {
			continue
		}
		if err != nil {
			return err
		}
		n.mu.Lock()
		n.cancelMining = nil
		// Вершина могла смениться между последней попыткой и захватом блокировки.
		if ctx.Err() != nil || n.ledger.LastBlock().Hash != parent.Hash {
			n.mu.Unlock()
			continue
		}
		err = n.accept(b)
		n.mu.Unlock()
		if err != nil {
			return err
		}
		if publish != nil {
			publish(b)
		}
	}
}
