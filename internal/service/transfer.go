package service

import (
	"errors"
	"math/big"
	"ucharge/internal/blockchain"

	"github.com/sirupsen/logrus"
)

type TransferService struct {
	ethClient  *blockchain.EthereumClient
	tronClient *blockchain.TronClient
	logger     *logrus.Logger
}

func NewTransferService(ethClient *blockchain.EthereumClient, tronClient *blockchain.TronClient, logger *logrus.Logger) *TransferService {
	return &TransferService{
		ethClient:  ethClient,
		tronClient: tronClient,
		logger:     logger,
	}
}

func (ts *TransferService) Transfer(req *blockchain.TransferRequest, privateKey string) (*blockchain.Transaction, error) {
	ts.logger.WithFields(logrus.Fields{
		"from":       req.From,
		"to":         req.To,
		"amount":     req.Amount,
		"token_type": req.TokenType,
		"network":    req.Network,
	}).Info("Processing transfer request")

	switch req.TokenType {
	case blockchain.ERC20:
		if ts.ethClient == nil {
			return nil, errors.New("ethereum client not initialized")
		}
		return ts.ethClient.Transfer(privateKey, req.To, req.Amount)
	case blockchain.TRC20:
		if ts.tronClient == nil {
			return nil, errors.New("tron client not initialized")
		}
		return ts.tronClient.TransferTRC20(privateKey, req.To, blockchain.TRC20USDTContract, req.Amount)
	default:
		return nil, errors.New("unsupported token type")
	}
}

func (ts *TransferService) GetBalance(address string, tokenType blockchain.TokenType) (*big.Int, error) {
	ts.logger.WithFields(logrus.Fields{
		"address":    address,
		"token_type": tokenType,
	}).Info("Getting balance")

	switch tokenType {
	case blockchain.ERC20:
		if ts.ethClient == nil {
			return nil, errors.New("ethereum client not initialized")
		}
		return ts.ethClient.GetBalance(address)
	case blockchain.TRC20:
		if ts.tronClient == nil {
			return nil, errors.New("tron client not initialized")
		}
		return ts.tronClient.GetTRC20Balance(address, blockchain.TRC20USDTContract)
	default:
		return nil, errors.New("unsupported token type")
	}
}

func (ts *TransferService) GetTransactionStatus(txHash string, tokenType blockchain.TokenType) (string, error) {
	ts.logger.WithFields(logrus.Fields{
		"tx_hash":    txHash,
		"token_type": tokenType,
	}).Info("Getting transaction status")

	switch tokenType {
	case blockchain.ERC20:
		if ts.ethClient == nil {
			return "", errors.New("ethereum client not initialized")
		}
		return ts.ethClient.GetTransactionStatus(txHash)
	case blockchain.TRC20:
		if ts.tronClient == nil {
			return "", errors.New("tron client not initialized")
		}
		confirmed, err := ts.tronClient.IsTransactionConfirmed(txHash)
		if err != nil {
			return "", err
		}
		if confirmed {
			return "success", nil
		}
		return "pending", nil
	default:
		return "", errors.New("unsupported token type")
	}
}

type BalanceResponse struct {
	Address     string `json:"address"`
	ERC20USDT   string `json:"erc20_usdt"`
	TRC20USDT   string `json:"trc20_usdt"`
	ERC20Status string `json:"erc20_status"`
	TRC20Status string `json:"trc20_status"`
}

func (ts *TransferService) GetAllBalances(address string) (*BalanceResponse, error) {
	response := &BalanceResponse{
		Address:     address,
		ERC20USDT:   "0",
		TRC20USDT:   "0",
		ERC20Status: "error",
		TRC20Status: "error",
	}

	// Get ERC20 balance
	if ts.ethClient != nil {
		balance, err := ts.ethClient.GetBalance(address)
		if err == nil {
			response.ERC20USDT = balance.String()
			response.ERC20Status = "success"
		} else {
			ts.logger.WithError(err).Error("Failed to get ERC20 balance")
		}
	}

	// Get TRC20 balance
	if ts.tronClient != nil {
		balance, err := ts.tronClient.GetTRC20Balance(address, blockchain.TRC20USDTContract)
		if err == nil {
			response.TRC20USDT = balance.String()
			response.TRC20Status = "success"
		} else {
			ts.logger.WithError(err).Error("Failed to get TRC20 balance")
		}
	}

	return response, nil
}
