package client

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"blockchain/internal/core"
	"blockchain/internal/node"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
)

type Gossip struct {
	ctx       context.Context
	tx, block *pubsub.Topic
}

func (p *P2P) StartGossip(ctx context.Context, n *node.Node) (*Gossip, error) {
	ps, err := pubsub.NewGossipSub(ctx, p.host, pubsub.WithFloodPublish(true))
	if err != nil {
		return nil, err
	}
	g := &Gossip{ctx: ctx}
	g.tx, err = ps.Join("/blockchain/tx/1.0.0")
	if err != nil {
		return nil, err
	}
	g.block, err = ps.Join("/blockchain/block/1.0.0")
	if err != nil {
		return nil, err
	}
	for _, topic := range []*pubsub.Topic{g.tx, g.block} {
		sub, err := topic.Subscribe()
		if err != nil {
			return nil, err
		}
		go func() {
			defer sub.Cancel()
			for {
				msg, err := sub.Next(ctx)
				if err != nil {
					return
				}
				if msg.GetFrom() == p.host.ID() {
					continue
				}
				if topic == g.tx {
					var tx core.Transaction
					if len(msg.Data) <= core.MaxTxSize && json.Unmarshal(msg.Data, &tx) == nil {
						_ = n.Submit(&tx)
					}
				} else {
					var b core.Block
					if len(msg.Data) <= core.MaxBlockSize && json.Unmarshal(msg.Data, &b) == nil {
						if errors.Is(n.Accept(&b), core.ErrUnknownParent) {
							select {
							case p.syncNow <- struct{}{}:
							default:
							}
						}
					}
				}
			}
		}()
	}
	return g, nil
}

func (g *Gossip) publish(topic *pubsub.Topic, value any) {
	data, err := json.Marshal(value)
	if err == nil {
		err = topic.Publish(g.ctx, data)
	}
	if err != nil && g.ctx.Err() == nil {
		log.Printf("publish: %v", err)
	}
}

func (g *Gossip) Transaction(tx *core.Transaction) { g.publish(g.tx, tx) }
func (g *Gossip) Block(b *core.Block)              { g.publish(g.block, b) }
