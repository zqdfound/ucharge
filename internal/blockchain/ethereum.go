package blockchain

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/sirupsen/logrus"
)

const (
	EthereumMainnetRPC  = "https://eth-mainnet.g.alchemy.com/v2/"
	EthereumTestnetRPC  = "https://eth-sepolia.g.alchemy.com/v2/"
	USDTContractAddress = "0xdAC17F958D2ee523a2206206994597C13D831ec7"
)

const erc20ABI = `[
	{
		"constant": true,
		"inputs": [{"name": "_owner", "type": "address"}],
		"name": "balanceOf",
		"outputs": [{"name": "balance", "type": "uint256"}],
		"type": "function"
	},
	{
		"constant": false,
		"inputs": [
			{"name": "_to", "type": "address"},
			{"name": "_value", "type": "uint256"}
		],
		"name": "transfer",
		"outputs": [{"name": "", "type": "bool"}],
		"type": "function"
	},
	{
		"constant": true,
		"inputs": [],
		"name": "decimals",
		"outputs": [{"name": "", "type": "uint8"}],
		"type": "function"
	}
]`

type EthereumClient struct {
	client   *ethclient.Client
	contract *bind.BoundContract
	abi      abi.ABI
	logger   *logrus.Logger
}

func NewEthereumClient(rpcURL string, logger *logrus.Logger) (*EthereumClient, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, err
	}

	contractABI, err := abi.JSON(strings.NewReader(erc20ABI))
	if err != nil {
		return nil, err
	}

	contractAddress := common.HexToAddress(USDTContractAddress)
	contract := bind.NewBoundContract(contractAddress, contractABI, client, client, client)

	return &EthereumClient{
		client:   client,
		contract: contract,
		abi:      contractABI,
		logger:   logger,
	}, nil
}

func (ec *EthereumClient) GetBalance(address string) (*big.Int, error) {
	addr := common.HexToAddress(address)

	var result []interface{}
	err := ec.contract.Call(nil, &result, "balanceOf", addr)
	if err != nil {
		ec.logger.WithError(err).Error("Failed to get balance")
		return nil, err
	}

	if len(result) == 0 {
		return big.NewInt(0), nil
	}

	balance, ok := result[0].(*big.Int)
	if !ok {
		return nil, errors.New("invalid balance format")
	}

	return balance, nil
}

func (ec *EthereumClient) Transfer(privateKeyHex, to, amountStr string) (*Transaction, error) {
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, err
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("invalid public key")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	amount := new(big.Int)
	amount, ok = amount.SetString(amountStr, 10)
	if !ok {
		return nil, errors.New("invalid amount")
	}

	nonce, err := ec.client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return nil, err
	}

	gasPrice, err := ec.client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, err
	}

	toAddress := common.HexToAddress(to)
	contractAddress := common.HexToAddress(USDTContractAddress)

	data, err := ec.abi.Pack("transfer", toAddress, amount)
	if err != nil {
		return nil, err
	}

	gasLimit := uint64(100000)

	tx := types.NewTransaction(nonce, contractAddress, big.NewInt(0), gasLimit, gasPrice, data)

	chainID, err := ec.client.NetworkID(context.Background())
	if err != nil {
		return nil, err
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return nil, err
	}

	err = ec.client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return nil, err
	}

	return &Transaction{
		Hash:      signedTx.Hash().Hex(),
		From:      fromAddress.Hex(),
		To:        to,
		Amount:    amount,
		TokenType: ERC20,
		Status:    "pending",
		GasPrice:  gasPrice,
		GasLimit:  gasLimit,
		Nonce:     nonce,
	}, nil
}

func (ec *EthereumClient) GetTransactionStatus(txHash string) (string, error) {
	hash := common.HexToHash(txHash)
	_, isPending, err := ec.client.TransactionByHash(context.Background(), hash)
	if err != nil {
		return "", err
	}

	if isPending {
		return "pending", nil
	}

	receipt, err := ec.client.TransactionReceipt(context.Background(), hash)
	if err != nil {
		return "", err
	}

	if receipt.Status == 1 {
		return "success", nil
	} else {
		return "failed", nil
	}
}
