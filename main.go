package main

import (
	"log"
	"net/http"
	"os"
)

const defaultRPC = "https://ethereum-rpc.publicnode.com"

func main() {
	rpc := os.Getenv("RPC_URL")
	if rpc == "" {
		rpc = defaultRPC
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	parser := NewInMemoryParser(rpc)
	stop := make(chan struct{})
	parser.StartPolling(stop)

	http.HandleFunc("/subscribe", parser.handleSubscribe)
	http.HandleFunc("/transactions", parser.handleTransactions)
	http.HandleFunc("/currentblock", parser.handleCurrentBlock)

	log.Printf("server on :%s rpc=%s", port, rpc)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
