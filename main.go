package main

import (
	"flag"
	"log"
	"net/http"
	"ucharge/internal/blockchain"
	"ucharge/internal/config"
	"ucharge/internal/handler"
	"ucharge/internal/service"
	"ucharge/internal/token"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	configPath := flag.String("config", "config-local.yaml", "Path to config file")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Setup logger
	logger := logrus.New()
	level, err := logrus.ParseLevel(cfg.Log.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	if cfg.Log.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{})
	}

	logger.Info("Starting USDT Transfer Platform...")

	// Initialize blockchain clients
	var ethClient *blockchain.EthereumClient
	var tronClient *blockchain.TronClient

	if cfg.Ethereum.RPCURL != "" {
		ethClient, err = blockchain.NewEthereumClient(cfg.Ethereum.RPCURL, logger)
		if err != nil {
			logger.WithError(err).Error("Failed to initialize Ethereum client")
		} else {
			logger.Info("Ethereum client initialized successfully")
		}
	}

	if cfg.Tron.RPCURL != "" {
		tronClient, err = blockchain.NewTronClient(cfg.Tron.RPCURL, logger)
		if err != nil {
			logger.WithError(err).Error("Failed to initialize Tron client")
		} else {
			logger.Info("Tron client initialized successfully")
		}
	}

	// Initialize services
	transferService := service.NewTransferService(ethClient, tronClient, logger)

	// Initialize token deployer
	var tokenDeployer *token.TokenDeployer
	if cfg.Ethereum.RPCURL != "" {
		tokenDeployer, err = token.NewTokenDeployer(cfg.Ethereum.RPCURL, logger)
		if err != nil {
			logger.WithError(err).Error("Failed to initialize token deployer")
		} else {
			logger.Info("Token deployer initialized successfully")
		}
	}

	// Initialize handlers
	h := handler.NewHandler(transferService, logger)
	var tokenHandler *handler.TokenHandler
	if tokenDeployer != nil {
		tokenHandler = handler.NewTokenHandler(tokenDeployer, logger)
	}

	// Setup Gin router
	if cfg.Log.Level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Security middleware
	router.Use(handler.SecurityHeadersMiddleware())
	router.Use(handler.ErrorHandlingMiddleware(logger))
	router.Use(handler.RateLimitMiddleware(cfg.Security.RateLimitRPS))

	// Serve static files
	router.Static("/static", "./web/static")
	router.LoadHTMLGlob("web/templates/*")

	// Web interface
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "USDT Transfer Platform",
		})
	})

	// API routes
	api := router.Group("/api")
	{
		api.GET("/health", h.HealthCheck)
		api.POST("/transfer", h.Transfer)
		api.POST("/balance", h.GetBalance)
		api.POST("/transaction/status", h.GetTransactionStatus)

		// Token management routes
		if tokenHandler != nil {
			tokens := api.Group("/tokens")
			{
				tokens.POST("/deploy", tokenHandler.DeployToken)
				tokens.GET("/list", tokenHandler.ListTokens)
				tokens.GET("/:address", tokenHandler.GetTokenInfo)
				tokens.POST("/balance", tokenHandler.GetTokenBalance)
			}
		}
	}

	// Start server
	address := cfg.Server.Host + ":" + cfg.Server.Port
	logger.WithField("address", address).Info("Server starting...")

	if cfg.Security.EnableHTTPS {
		logger.Info("Starting HTTPS server...")
		log.Fatal(router.RunTLS(address, cfg.Security.CertFile, cfg.Security.KeyFile))
	} else {
		logger.Info("Starting HTTP server...")
		log.Fatal(router.Run(address))
	}
}
