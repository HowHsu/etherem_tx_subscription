package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
)

type rpcRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
	ID      int         `json:"id"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (p *InMemoryParser) rpcCall(method string, params interface{}) (json.RawMessage, error) {
	reqBody := rpcRequest{JSONRPC: "2.0", Method: method, Params: params, ID: 1}
	b, _ := json.Marshal(reqBody)
	resp, err := p.httpClient.Post(p.rpcURL, "application/json", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var r rpcResponse
	if err := json.Unmarshal(respBytes, &r); err != nil {
		return nil, err
	}
	if r.Error != nil {
		return nil, errors.New(r.Error.Message)
	}
	return r.Result, nil
}

func (p *InMemoryParser) getBlockNumber() (uint64, error) {
	res, err := p.rpcCall("eth_blockNumber", []interface{}{})
	if err != nil {
		return 0, err
	}
	var hexStr string
	if err := json.Unmarshal(res, &hexStr); err != nil {
		return 0, err
	}
	return hexToUint64(hexStr)
}

func (p *InMemoryParser) getBlockByNumber(num uint64) (map[string]interface{}, error) {
	hex := "0x" + strconv.FormatUint(num, 16)
	res, err := p.rpcCall("eth_getBlockByNumber", []interface{}{hex, true})
	if err != nil {
		return nil, err
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(res, &obj); err != nil {
		return nil, err
	}
	return obj, nil
}
