package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (p *InMemoryParser) handleSubscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only POST", 405)
		return
	}
	var body struct{ Address string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	ok := p.Subscribe(body.Address)
	json.NewEncoder(w).Encode(map[string]any{"subscribed": ok, "address": normalizeAddress(body.Address)})
}

func (p *InMemoryParser) handleTransactions(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("address")
	if addr == "" {
		http.Error(w, "address required", 400)
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	all := p.GetTransactions(addr)
	start := (page - 1) * limit
	if start >= len(all) {
		json.NewEncoder(w).Encode(map[string]any{
			"page":  page, "limit": limit, "total": len(all), "data": []Transaction{},
		})
		return
	}
	end := start + limit
	if end > len(all) {
		end = len(all)
	}
	json.NewEncoder(w).Encode(map[string]any{
		"page":  page,
		"limit": limit,
		"total": len(all),
		"data":  all[start:end],
	})
}

func (p *InMemoryParser) handleCurrentBlock(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]int{"block": p.GetCurrentBlock()})
}
