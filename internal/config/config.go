package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Ethereum EthereumConfig `mapstructure:"ethereum"`
	Tron     TronConfig     `mapstructure:"tron"`
	Security SecurityConfig `mapstructure:"security"`
	Log      LogConfig      `mapstructure:"log"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

type EthereumConfig struct {
	RPCURL             string  `mapstructure:"rpc_url"`
	USDTContract       string  `mapstructure:"usdt_contract"`
	ChainID            int64   `mapstructure:"chain_id"`
	GasLimit           uint64  `mapstructure:"gas_limit"`
	GasPriceMultiplier float64 `mapstructure:"gas_price_multiplier"`
}

type TronConfig struct {
	RPCURL       string `mapstructure:"rpc_url"`
	USDTContract string `mapstructure:"usdt_contract"`
	FeeLimit     int64  `mapstructure:"fee_limit"`
}

type SecurityConfig struct {
	EnableHTTPS    bool   `mapstructure:"enable_https"`
	CertFile       string `mapstructure:"cert_file"`
	KeyFile        string `mapstructure:"key_file"`
	RateLimitRPS   int    `mapstructure:"rate_limit_rps"`
	MaxRequestSize string `mapstructure:"max_request_size"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// Set default values
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("ethereum.rpc_url", "https://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY")
	viper.SetDefault("ethereum.usdt_contract", "0xdAC17F958D2ee523a2206206994597C13D831ec7")
	viper.SetDefault("ethereum.chain_id", 1)
	viper.SetDefault("ethereum.gas_limit", 100000)
	viper.SetDefault("ethereum.gas_price_multiplier", 1.2)
	viper.SetDefault("tron.rpc_url", "grpc.trongrid.io:50051")
	viper.SetDefault("tron.usdt_contract", "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t")
	viper.SetDefault("tron.fee_limit", 100000000)
	viper.SetDefault("security.enable_https", false)
	viper.SetDefault("security.rate_limit_rps", 10)
	viper.SetDefault("security.max_request_size", "1MB")
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
	viper.SetDefault("log.output", "stdout")

	// Allow environment variables
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
