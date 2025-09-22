package handler

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/fbsobreira/gotron-sdk/pkg/address"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Validator struct {
	logger *logrus.Logger
}

func NewValidator(logger *logrus.Logger) *Validator {
	return &Validator{logger: logger}
}

func (v *Validator) ValidateEthereumAddress(addr string) error {
	if !strings.HasPrefix(addr, "0x") {
		return fmt.Errorf("ethereum address must start with 0x")
	}

	if len(addr) != 42 {
		return fmt.Errorf("ethereum address must be 42 characters long")
	}

	matched, _ := regexp.MatchString("^0x[a-fA-F0-9]{40}$", addr)
	if !matched {
		return fmt.Errorf("invalid ethereum address format")
	}

	return nil
}

func (v *Validator) ValidateTronAddress(addr string) error {
	if !strings.HasPrefix(addr, "T") {
		return fmt.Errorf("tron address must start with T")
	}

	if len(addr) != 34 {
		return fmt.Errorf("tron address must be 34 characters long")
	}

	_, err := address.Base58ToAddress(addr)
	if err != nil {
		return fmt.Errorf("invalid tron address: %v", err)
	}

	return nil
}

func (v *Validator) ValidatePrivateKey(privKey string, tokenType string) error {
	if len(privKey) == 0 {
		return fmt.Errorf("private key cannot be empty")
	}

	switch tokenType {
	case "erc20":
		if len(privKey) != 64 {
			return fmt.Errorf("ethereum private key must be 64 characters")
		}

		privateKey, err := crypto.HexToECDSA(privKey)
		if err != nil {
			return fmt.Errorf("invalid ethereum private key: %v", err)
		}

		publicKey := privateKey.Public()
		_, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			return fmt.Errorf("invalid ethereum private key format")
		}

	case "trc20":
		if len(privKey) != 64 {
			return fmt.Errorf("tron private key must be 64 characters")
		}

		matched, _ := regexp.MatchString("^[a-fA-F0-9]{64}$", privKey)
		if !matched {
			return fmt.Errorf("invalid tron private key format")
		}
	}

	return nil
}

func (v *Validator) ValidateAmount(amountStr string) (*big.Int, error) {
	if len(amountStr) == 0 {
		return nil, fmt.Errorf("amount cannot be empty")
	}

	amount := new(big.Int)
	amount, ok := amount.SetString(amountStr, 10)
	if !ok {
		return nil, fmt.Errorf("invalid amount format")
	}

	if amount.Cmp(big.NewInt(0)) <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	// Maximum USDT amount check (prevent overflow)
	maxAmount := new(big.Int)
	maxAmount.SetString("100000000000000", 10) // 100M USDT with 6 decimals
	if amount.Cmp(maxAmount) > 0 {
		return nil, fmt.Errorf("amount too large")
	}

	return amount, nil
}

func (v *Validator) ValidateTransferRequest(req *TransferRequest) error {
	if req.TokenType != "erc20" && req.TokenType != "trc20" {
		return fmt.Errorf("token_type must be 'erc20' or 'trc20'")
	}

	// Validate addresses based on token type
	switch req.TokenType {
	case "erc20":
		if err := v.ValidateEthereumAddress(req.From); err != nil {
			return fmt.Errorf("invalid from address: %v", err)
		}
		if err := v.ValidateEthereumAddress(req.To); err != nil {
			return fmt.Errorf("invalid to address: %v", err)
		}
	case "trc20":
		if err := v.ValidateTronAddress(req.From); err != nil {
			return fmt.Errorf("invalid from address: %v", err)
		}
		if err := v.ValidateTronAddress(req.To); err != nil {
			return fmt.Errorf("invalid to address: %v", err)
		}
	}

	// Validate amount
	_, err := v.ValidateAmount(req.Amount)
	if err != nil {
		return fmt.Errorf("invalid amount: %v", err)
	}

	// Validate private key
	if err := v.ValidatePrivateKey(req.PrivateKey, req.TokenType); err != nil {
		return fmt.Errorf("invalid private key: %v", err)
	}

	// Check if from and to addresses are different
	if strings.EqualFold(req.From, req.To) {
		return fmt.Errorf("from and to addresses cannot be the same")
	}

	return nil
}

// Rate limiting middleware
func RateLimitMiddleware(rps int) gin.HandlerFunc {
	requests := make(map[string][]time.Time)

	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		now := time.Now()

		// Clean old requests
		if times, exists := requests[clientIP]; exists {
			var validTimes []time.Time
			for _, t := range times {
				if now.Sub(t) < time.Minute {
					validTimes = append(validTimes, t)
				}
			}
			requests[clientIP] = validTimes
		}

		// Check rate limit
		if len(requests[clientIP]) >= rps {
			c.JSON(http.StatusTooManyRequests, Response{
				Success: false,
				Error:   "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}

		// Add current request
		requests[clientIP] = append(requests[clientIP], now)
		c.Next()
	}
}

// Security headers middleware
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'")
		c.Next()
	}
}

// Error handling middleware
func ErrorHandlingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.WithField("panic", err).Error("Panic occurred")
				c.JSON(http.StatusInternalServerError, Response{
					Success: false,
					Error:   "Internal server error",
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}
