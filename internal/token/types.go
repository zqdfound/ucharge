package token

import (
	"math/big"
	"time"
)

// TokenInfo represents the metadata of a custom token
type TokenInfo struct {
	Name         string    `json:"name"`
	Symbol       string    `json:"symbol"`
	Decimals     uint8     `json:"decimals"`
	TotalSupply  string    `json:"total_supply"`
	Owner        string    `json:"owner"`
	ContractAddr string    `json:"contract_address,omitempty"`
	TxHash       string    `json:"transaction_hash,omitempty"`
	Network      string    `json:"network"`
	CreatedAt    time.Time `json:"created_at"`
	Status       string    `json:"status"` // pending, deployed, failed
}

// DeployRequest represents a token deployment request
type DeployRequest struct {
	Name        string `json:"name" binding:"required"`
	Symbol      string `json:"symbol" binding:"required"`
	Decimals    uint8  `json:"decimals" binding:"required"`
	TotalSupply string `json:"total_supply" binding:"required"`
	Owner       string `json:"owner" binding:"required"`
	PrivateKey  string `json:"private_key" binding:"required"`
	Network     string `json:"network" binding:"required"` // ethereum, tron
}

// MintRequest represents a token minting request
type MintRequest struct {
	ContractAddress string `json:"contract_address" binding:"required"`
	To              string `json:"to" binding:"required"`
	Amount          string `json:"amount" binding:"required"`
	PrivateKey      string `json:"private_key" binding:"required"`
	Network         string `json:"network" binding:"required"`
}

// TokenTransferRequest represents a custom token transfer request
type TokenTransferRequest struct {
	ContractAddress string `json:"contract_address" binding:"required"`
	From            string `json:"from" binding:"required"`
	To              string `json:"to" binding:"required"`
	Amount          string `json:"amount" binding:"required"`
	PrivateKey      string `json:"private_key" binding:"required"`
	Network         string `json:"network" binding:"required"`
}

// TokenBalance represents token balance information
type TokenBalance struct {
	Address         string     `json:"address"`
	ContractAddress string     `json:"contract_address"`
	Balance         string     `json:"balance"`
	TokenInfo       *TokenInfo `json:"token_info,omitempty"`
}

// DeploymentResult represents the result of a token deployment
type DeploymentResult struct {
	TokenInfo       *TokenInfo `json:"token_info"`
	TransactionHash string     `json:"transaction_hash"`
	ContractAddress string     `json:"contract_address"`
	GasUsed         uint64     `json:"gas_used,omitempty"`
	DeploymentCost  string     `json:"deployment_cost,omitempty"`
}

// TokenOperation represents various token operations
type TokenOperation struct {
	OperationType   string     `json:"operation_type"` // deploy, mint, transfer, burn
	TokenInfo       *TokenInfo `json:"token_info,omitempty"`
	From            string     `json:"from,omitempty"`
	To              string     `json:"to,omitempty"`
	Amount          *big.Int   `json:"amount,omitempty"`
	TransactionHash string     `json:"transaction_hash"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

// TokenRegistry represents a registry of deployed tokens
type TokenRegistry struct {
	Tokens map[string]*TokenInfo `json:"tokens"` // contract address -> token info
}

// Validation constants
const (
	MinTokenNameLength   = 1
	MaxTokenNameLength   = 50
	MinTokenSymbolLength = 1
	MaxTokenSymbolLength = 10
	MinDecimals          = 0
	MaxDecimals          = 18
	MaxTotalSupply       = "1000000000000000000000000000" // 1 billion * 10^18
)
