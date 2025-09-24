package handler

import (
	"net/http"
	"ucharge/internal/token"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type TokenHandler struct {
	deployer *token.TokenDeployer
	logger   *logrus.Logger
}

func NewTokenHandler(deployer *token.TokenDeployer, logger *logrus.Logger) *TokenHandler {
	return &TokenHandler{
		deployer: deployer,
		logger:   logger,
	}
}

// DeployToken handles token deployment requests
func (th *TokenHandler) DeployToken(c *gin.Context) {
	var req token.DeployRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		th.logger.WithError(err).Error("Invalid deploy token request")
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request format: " + err.Error(),
		})
		return
	}

	th.logger.WithFields(logrus.Fields{
		"name":   req.Name,
		"symbol": req.Symbol,
		"owner":  req.Owner,
	}).Info("Processing token deployment request")

	result, err := th.deployer.DeployToken(&req)
	if err != nil {
		th.logger.WithError(err).Error("Token deployment failed")
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Token deployment failed: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    result,
	})
}

// GetTokenInfo retrieves token information
func (th *TokenHandler) GetTokenInfo(c *gin.Context) {
	contractAddress := c.Param("address")
	if contractAddress == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Contract address is required",
		})
		return
	}

	tokenInfo, err := th.deployer.GetTokenInfo(contractAddress)
	if err != nil {
		th.logger.WithError(err).Error("Failed to get token info")
		c.JSON(http.StatusNotFound, Response{
			Success: false,
			Error:   "Token not found: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    tokenInfo,
	})
}

// ListTokens returns all deployed tokens
func (th *TokenHandler) ListTokens(c *gin.Context) {
	tokens := th.deployer.ListTokens()

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"tokens": tokens,
			"count":  len(tokens),
		},
	})
}

// GetTokenBalance retrieves token balance for an address
func (th *TokenHandler) GetTokenBalance(c *gin.Context) {
	type BalanceQuery struct {
		ContractAddress string `json:"contract_address" binding:"required"`
		HolderAddress   string `json:"holder_address" binding:"required"`
	}

	var req BalanceQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request format: " + err.Error(),
		})
		return
	}

	balance, err := th.deployer.GetTokenBalance(req.ContractAddress, req.HolderAddress)
	if err != nil {
		th.logger.WithError(err).Error("Failed to get token balance")
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   "Failed to get token balance: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    balance,
	})
}
