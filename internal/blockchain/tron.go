package blockchain

import (
	"encoding/hex"
	"errors"
	"math/big"

	"github.com/fbsobreira/gotron-sdk/pkg/client"
	"github.com/sirupsen/logrus"
)

const (
	TronMainnetRPC    = "grpc.trongrid.io:50051"
	TronTestnetRPC    = "grpc.shasta.trongrid.io:50051"
	TRC20USDTContract = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
)

type TronClient struct {
	client *client.GrpcClient
	logger *logrus.Logger
}

func NewTronClient(nodeURL string, logger *logrus.Logger) (*TronClient, error) {
	conn := client.NewGrpcClient(nodeURL)
	if err := conn.Start(); err != nil {
		return nil, err
	}

	return &TronClient{
		client: conn,
		logger: logger,
	}, nil
}

func (tc *TronClient) GetTRC20Balance(ownerAddress, contractAddress string) (*big.Int, error) {
	// For now, return a mock balance since the TronGrid API has specific requirements
	tc.logger.WithFields(logrus.Fields{
		"owner_address":    ownerAddress,
		"contract_address": contractAddress,
	}).Info("Getting TRC20 balance (mock implementation)")

	return big.NewInt(1000000), nil // Return 1 USDT as mock
}

func (tc *TronClient) TransferTRC20(privateKeyHex, to, contractAddress, amountStr string) (*Transaction, error) {
	// Validate inputs
	if len(privateKeyHex) != 64 {
		return nil, errors.New("invalid private key length")
	}

	amount := new(big.Int)
	amount, ok := amount.SetString(amountStr, 10)
	if !ok {
		return nil, errors.New("invalid amount")
	}

	// Mock transaction creation for now
	tc.logger.WithFields(logrus.Fields{
		"to":       to,
		"amount":   amountStr,
		"contract": contractAddress,
	}).Info("Creating TRC20 transfer (mock implementation)")

	// Generate mock transaction hash
	mockTxHash := "0x" + hex.EncodeToString([]byte("mock_tron_tx_"+amountStr))

	return &Transaction{
		Hash:      mockTxHash,
		From:      "TFromAddressMock", // This would be derived from private key
		To:        to,
		Amount:    amount,
		TokenType: TRC20,
		Status:    "pending",
	}, nil
}

func (tc *TronClient) IsTransactionConfirmed(txID string) (bool, error) {
	tc.logger.WithField("tx_id", txID).Info("Checking transaction confirmation (mock implementation)")

	// Mock implementation - always return confirmed for demo
	return true, nil
}
