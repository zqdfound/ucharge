package handler

import (
	"net/http"
	"ucharge/internal/blockchain"
	"ucharge/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	transferService *service.TransferService
	validator       *Validator
	logger          *logrus.Logger
}

func NewHandler(transferService *service.TransferService, logger *logrus.Logger) *Handler {
	return &Handler{
		transferService: transferService,
		validator:       NewValidator(logger),
		logger:          logger,
	}
}

type TransferRequest struct {
	From       string `json:"from" binding:"required"`
	To         string `json:"to" binding:"required"`
	Amount     string `json:"amount" binding:"required"`
	TokenType  string `json:"token_type" binding:"required"`
	PrivateKey string `json:"private_key" binding:"required"`
}

type BalanceRequest struct {
	Address   string `json:"address" binding:"required"`
	TokenType string `json:"token_type"`
}

type TransactionStatusRequest struct {
	TxHash    string `json:"tx_hash" binding:"required"`
	TokenType string `json:"token_type" binding:"required"`
}

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func (h *Handler) Transfer(c *gin.Context) {
	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid transfer request")
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request format: " + err.Error(),
		})
		return
	}

	// Validate request
	if err := h.validator.ValidateTransferRequest(&req); err != nil {
		h.logger.WithError(err).Error("Transfer request validation failed")
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Convert token type
	var tokenType blockchain.TokenType
	switch req.TokenType {
	case "erc20":
		tokenType = blockchain.ERC20
	case "trc20":
		tokenType = blockchain.TRC20
	default:
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Unsupported token type. Use 'erc20' or 'trc20'",
		})
		return
	}

	transferReq := &blockchain.TransferRequest{
		From:      req.From,
		To:        req.To,
		Amount:    req.Amount,
		TokenType: tokenType,
	}

	tx, err := h.transferService.Transfer(transferReq, req.PrivateKey)
	if err != nil {
		h.logger.WithError(err).Error("Transfer failed")
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Transfer failed: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    tx,
	})
}

func (h *Handler) GetBalance(c *gin.Context) {
	var req BalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid balance request")
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	// If no token type specified, get all balances
	if req.TokenType == "" {
		balances, err := h.transferService.GetAllBalances(req.Address)
		if err != nil {
			h.logger.WithError(err).Error("Failed to get balances")
			c.JSON(http.StatusInternalServerError, Response{
				Success: false,
				Error:   "Failed to get balances: " + err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, Response{
			Success: true,
			Data:    balances,
		})
		return
	}

	// Get specific token balance
	var tokenType blockchain.TokenType
	switch req.TokenType {
	case "erc20":
		tokenType = blockchain.ERC20
	case "trc20":
		tokenType = blockchain.TRC20
	default:
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Unsupported token type. Use 'erc20' or 'trc20'",
		})
		return
	}

	balance, err := h.transferService.GetBalance(req.Address, tokenType)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get balance")
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get balance: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"address":    req.Address,
			"balance":    balance.String(),
			"token_type": req.TokenType,
		},
	})
}

func (h *Handler) GetTransactionStatus(c *gin.Context) {
	var req TransactionStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid transaction status request")
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	var tokenType blockchain.TokenType
	switch req.TokenType {
	case "erc20":
		tokenType = blockchain.ERC20
	case "trc20":
		tokenType = blockchain.TRC20
	default:
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Unsupported token type. Use 'erc20' or 'trc20'",
		})
		return
	}

	status, err := h.transferService.GetTransactionStatus(req.TxHash, tokenType)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get transaction status")
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get transaction status: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"tx_hash":    req.TxHash,
			"status":     status,
			"token_type": req.TokenType,
		},
	})
}

func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    map[string]string{"status": "healthy"},
	})
}
