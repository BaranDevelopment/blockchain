package storage

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"blockchain/internal/core"
	bolt "go.etcd.io/bbolt"
)

type Store struct{ db *bolt.DB }

var blocks = []byte("blocks")

// Журнал сохраняет и боковые ветки. Порядок приёма гарантирует, что
// при восстановлении родитель будет проверен раньше потомка.
func Open(path string) (*Store, *core.Ledger, error) {
	return OpenFor(path, core.Issuer)
}

func OpenFor(path, issuer string) (*Store, *core.Ledger, error) {
	l, err := core.NewLedgerFor(issuer)
	if err != nil {
		return nil, nil, err
	}
	db, err := bolt.Open(path, 0600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		return nil, nil, err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(blocks)
		if b == nil {
			if k, _ := tx.Cursor().First(); k != nil {
				return errors.New("unknown database format")
			}
			b, err = tx.CreateBucket(blocks)
			if err != nil {
				return err
			}
			return b.Put(make([]byte, 8), []byte(l.LastBlock().Hash))
		}
		if string(b.Get(make([]byte, 8))) != l.LastBlock().Hash {
			return errors.New("invalid genesis")
		}
		for i := uint64(1); i <= b.Sequence(); i++ {
			var block core.Block
			if err := json.Unmarshal(b.Get(binary.BigEndian.AppendUint64(nil, i)), &block); err != nil {
				return fmt.Errorf("record %d: %w", i, err)
			}
			if err := l.Append(&block); err != nil {
				return fmt.Errorf("record %d: %w", i, err)
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return &Store{db}, l, nil
}

func (s *Store) Save(block *core.Block) error {
	data, err := json.Marshal(block)
	if err != nil {
		return err
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(blocks)
		id, err := b.NextSequence()
		if err != nil {
			return err
		}
		return b.Put(binary.BigEndian.AppendUint64(nil, id), data)
	})
}

func (s *Store) Close() error { return s.db.Close() }
