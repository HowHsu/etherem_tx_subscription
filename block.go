package main

import (
	"fmt"
	"log"
	"sync"
	"time"
)

const pollInterval = 5 * time.Second
const parallelism = 5

func (p *InMemoryParser) processBlock(num uint64) error {
	block, err := p.getBlockByNumber(num)
	if err != nil {
		return err
	}
	ts := uint64(0)
	if t, ok := block["timestamp"].(string); ok {
		if v, err := hexToUint64(t); err == nil {
			ts = v
		}
	}
	rawTxs, ok := block["transactions"].([]interface{})
	if !ok {
		return nil
	}
	p.mu.RLock()
	snap := make(map[string]struct{}, len(p.subscribed))
	for k := range p.subscribed {
		snap[k] = struct{}{}
	}
	p.mu.RUnlock()
	if len(snap) == 0 {
		return nil
	}
	for _, r := range rawTxs {
		txobj, ok := r.(map[string]interface{})
		if !ok {
			continue
		}
		from := normalizeAddress(fmt.Sprint(txobj["from"]))
		to := normalizeAddress(fmt.Sprint(txobj["to"]))
		hash := fmt.Sprint(txobj["hash"])
		valHex := fmt.Sprint(txobj["value"])
		value, _ := hexToBigIntString(valHex)
		tx := Transaction{Hash: hash, From: from, To: to, ValueWei: value, BlockNumber: num, Timestamp: ts}

		matchAddrs := []string{}
		if _, ok := snap[from]; ok {
			matchAddrs = append(matchAddrs, from)
		}
		if _, ok := snap[to]; ok {
			matchAddrs = append(matchAddrs, to)
		}
		if len(matchAddrs) == 0 {
			continue
		}
		p.mu.Lock()
		for _, addr := range matchAddrs {
			if _, seen := p.seen[addr][hash]; seen {
				continue
			}
			p.seen[addr][hash] = struct{}{}
			p.txs[addr] = append(p.txs[addr], tx)
		}
		p.mu.Unlock()
	}
	p.mu.Lock()
	if num > p.currentBlock {
		p.currentBlock = num
	}
	p.mu.Unlock()
	return nil
}

func (p *InMemoryParser) StartPolling(stop <-chan struct{}) {
	go func() {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				latest, err := p.getBlockNumber()
				if err != nil {
					log.Println("blockNumber err:", err)
					continue
				}
				p.mu.RLock()
				cur := p.currentBlock
				p.mu.RUnlock()
				if cur == 0 && latest > 0 {
					cur = latest - 1
				}
				if latest <= cur {
					continue
				}
				blocks := make(chan uint64, parallelism)
				var wg sync.WaitGroup
				for i := 0; i < parallelism; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						for b := range blocks {
							if err := p.processBlock(b); err != nil {
								log.Printf("process block %d err: %v", b, err)
							}
						}
					}()
				}
				for b := cur + 1; b <= latest; b++ {
					blocks <- b
				}
				close(blocks)
				wg.Wait()
			}
		}
	}()
}
