package main

import (
	"net/http"
	"strings"
	"sync"
)

// Parser interface
type Parser interface {
	GetCurrentBlock() int
	Subscribe(address string) bool
	GetTransactions(address string) []Transaction
}

// InMemoryParser implements Parser
type InMemoryParser struct {
	rpcURL string

	mu sync.RWMutex
	// subscribed addresses
	subscribed map[string]struct{}
	// map address -> []Transaction
	txs map[string][]Transaction
	// dedup: map[address]map[txHash]struct{}
	seen map[string]map[string]struct{}

	currentBlock uint64
	httpClient   *http.Client
}

func NewInMemoryParser(rpcURL string) *InMemoryParser {
	return &InMemoryParser{
		rpcURL:     rpcURL,
		subscribed: make(map[string]struct{}),
		txs:        make(map[string][]Transaction),
		seen:       make(map[string]map[string]struct{}),
		httpClient: &http.Client{},
	}
}

func normalizeAddress(a string) string {
	a = strings.TrimSpace(a)
	if a == "" {
		return a
	}
	if !strings.HasPrefix(a, "0x") {
		a = "0x" + a
	}
	return strings.ToLower(a)
}

func (p *InMemoryParser) GetCurrentBlock() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return int(p.currentBlock)
}

func (p *InMemoryParser) Subscribe(address string) bool {
	addr := normalizeAddress(address)
	if addr == "" {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, exists := p.subscribed[addr]; exists {
		return false
	}
	p.subscribed[addr] = struct{}{}
	if _, ok := p.txs[addr]; !ok {
		p.txs[addr] = []Transaction{}
	}
	if _, ok := p.seen[addr]; !ok {
		p.seen[addr] = make(map[string]struct{})
	}
	return true
}

func (p *InMemoryParser) GetTransactions(address string) []Transaction {
	addr := normalizeAddress(address)
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]Transaction, len(p.txs[addr]))
	copy(out, p.txs[addr])
	return out
}
