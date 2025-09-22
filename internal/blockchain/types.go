package blockchain

import (
	"math/big"
)

type Network string

const (
	Ethereum Network = "ethereum"
	Tron     Network = "tron"
)

type TokenType string

const (
	ERC20 TokenType = "erc20"
	TRC20 TokenType = "trc20"
)

type Wallet struct {
	Address    string
	PrivateKey string
	Network    Network
}

type Transaction struct {
	Hash      string
	From      string
	To        string
	Amount    *big.Int
	TokenType TokenType
	Status    string
	GasPrice  *big.Int
	GasLimit  uint64
	Nonce     uint64
	BlockHash string
}

type TransferRequest struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Amount    string    `json:"amount"`
	TokenType TokenType `json:"token_type"`
	Network   Network   `json:"network"`
}

type Balance struct {
	Address   string
	Balance   *big.Int
	TokenType TokenType
	Network   Network
}
