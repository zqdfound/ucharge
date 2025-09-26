package token

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/sirupsen/logrus"
)

const contractBytecode = "608060405234801561001057600080fd5b50604051610c66380380610c66833981016040819052610031916101fd565b600085815260006020819052604090205483516100559060019060208701906100a4565b50825161006990600290602086019061010a565b506003805460ff191660ff841617905580600019810161008d576000928352505b600455600580546001600160a01b0319166001600160a01b03909216919091179055506102719050565b8280546100b0906102315b90600052602060002090601f0160209004810192826100d2576000855561011b565b82601f106100eb57805160ff191683800117855561011b565b8280016001018555821561011b579182015b828111156101185782518255916020019190600101906100fd565b50505b50610127929150610138565b90565b5b80821115610127576000815560010161012c565b600080600080600060a08688031215610154578081fd5b85516020870151604088015160608901516080909901519398939750919560020b945090920b92509050565b600082601f830112610190578081fd5b81516020820160008111156101a757506101a7565b604051601f8201601f191681018481106001600160401b03821117156101cf576101cf610260565b8352818301915082860160008111156101e657506101e6565b5050505092915050565b600080fd5b80516001600160a01b0381168114610204578182fd5b919050565b6000806000806080858703121561021e578384fd5b845193506020850151925061023560408601610207565b915061024360608601610207565b905092959194509250565b6000600182811c908216806102645750607f821691505b60208210811415610285575b60006127106001600160e01b031982168301610285578282fd5b50919050565b634e487b7160e01b600052604160045260246000fd5b6109e780620002b06000396000f3fe608060405234801561001057600080fd5b506004361061012c5760003560e01c8063a457c2d7116100ad578063dd62ed3e11610071578063dd62ed3e1461027b578063f2fde38b146102ae578063f46eccc4146102c1578063f9f92be4146102d4578063ffa1ad74146102e757600080fd5b8063a457c2d714610219578063a9059cbb1461022c578063c024666814610240578063dd467064146102535b8063313ce567116100f4578063313ce567146101bd57806339509351146101d257806340c10f19146101e5578063695ef6bf146101fa57806370a082311461020d57600080fd5b806306fdde0314610131578063095ea7b31461014f57806318160ddd1461017257806323b872dd14610184578063313ce567146101bd575b600080fd5b610139610319565b6040516101469190610840565b60405180910390f35b61016261015d366004610816565b6103ab565b6040519015158152602001610146565b6002545b604051908152602001610146565b610162610192366004610816565b6003546040516370a0823160e01b81526001600160a01b038316600482015260009182917370a08231000000000000000000000000000000000000906044016020604051808303816000875af11580156101f1573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061021591906107fb565b9050919050565b61016261022736600461057e565b6103c3565b61016261023a366004610816565b61043e565b61016261024e366004610764565b61044c565b610162610261366004610764565b6001600160a01b03166000908152600860205260409020805460ff19169055600190565b610176610289366004610764565b610563565b6102c16102bc366004610747565b61058e565b005b6001600160a01b03166000908152600860205260409020805460ff1916600117905590565b6102c16102e2366004610747565b610640565b6102ef6106e9565b60405161014691905b60405161030390829061095d565b60405180910390a250565b606060018054610328906109b0565b80601f0160208091040260200160405190810160405280929190818152602001828054610354906109b0565b80156103a15780601f10610376576101008083540402835291602001916103a1565b820191906000526020600020905b81548152906001019060200180831161038457829003601f168201915b5050505050905090565b60006103b83384846106fe565b506001949350505050565b336000818152600660209081526040808320600160601b85168452909152812054909190838110156104315760405162461bcd60e51b815260206004820152602560248201527f45524332303a2064656372656173656420616c6c6f77616e63652062656c6f77604482015264207a65726f60d81b60648201526084015b60405180910390fd5b61043e82868684036106fe565b506001949350505050565b60006103b8338484610822565b6005546001600160a01b031633146104765760405162461bcd60e51b815260040161042890610893565b6001600160a01b0382166104cc5760405162461bcd60e51b815260206004820152601f60248201527f45524332303a206d696e7420746f20746865207a65726f20616464726573730060448201526064016104428201526084016101f0565b80600260008282546104de9190610985565b90915550506001600160a01b0382166000908152602081905260408120805483929061050b908490610985565b90915550506040518181526001600160a01b038316906000907fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef9060200160405180910390a35050565b6001600160a01b03918216600090815260066020908152604080832093909416825291909152205490565b6005546001600160a01b031633146105b85760405162461bcd60e51b815260040161042890610893565b6001600160a01b03811661060e5760405162461bcd60e51b815260206004820152602660248201527f4f776e61626c653a206e6577206f776e657220697320746865207a65726f206160448201526564647265737360d01b6064820152608401610156565b6005546040516001600160a01b038084169216907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e090600090a3600580546001600160a01b0319166001600160a01b0392909216919091179055565b6005546001600160a01b0316331461066a5760405162461bcd60e51b815260040161042890610893565b6001600160a01b0381166106b05760405162461bcd60e51b815260206004820152600d60248201526c496e76616c6964206164647265737360981b6044820152606401610156565b6001600160a01b03166000908152600860205260409020805460ff19166001179055565b60606004805461032890610899565b6001600160a01b0383166107605760405162461bcd60e51b8152602060048201526024808201527f45524332303a20617070726f76652066726f6d20746865207a65726f206164646044820152637265737360e01b6064820152608401610156565b6001600160a01b0382166107c15760405162461bcd60e51b815260206004820152602260248201527f45524332303a20617070726f766520746f20746865207a65726f206164647265604482015261737360f01b6064820152608401610156565b6001600160a01b0383811660008181526006602090815260408083209487168084529482529182902085905590518481527f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925910160405180910390a3505050565b6001600160a01b0383166108865760405162461bcd60e51b815260206004820152602560248201527f45524332303a207472616e736665722066726f6d20746865207a65726f206164604482015264647265737360d81b6064820152608401610156565b6001600160a01b0382166108e85760405162461bcd60e51b815260206004820152602360248201527f45524332303a207472616e7366657220746f20746865207a65726f206164647260448201526265737360e81b6064820152608401610156565b6001600160a01b038316600090815260208190526040902054818110156109605760405162461bcd60e51b815260206004820152602660248201527f45524332303a207472616e7366657220616d6f756e7420657863656564732062604482015265616c616e636560d01b6064820152608401610156565b6001600160a01b0380851660009081526020819052604080822085850390559185168152908120805484929061097b908490610985565b909155505060405183815290946001600160a01b0380871692908816917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef910160405180910390a350505050565b600080fd5b80356001600160a01b03811681146109f757600080fd5b919050565b6000602082840312156100bb57600080fd5b6100c4826109e0565b9392505050565b600080604083850312156100dd57600080fd5b6100e6836109e0565b946020939093013593505050565b60006020828403121561010557600080fd5b5035919050565b6000602080835283518082850152600091825b8181101561013a5785810183015185820160400152820161011e565b8181111561014b5750600060408382860101525b50601f01601f1916929092016040019392505050565b6020808252818101527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572604082015260600190565b600082198211156101a9576101a96101f9565b500190565b6000828210156101c0576101c06101f9565b500390565b600181811c908216806101d957607f821691505b602082108114156101fa57634e487b7160e01b600052602260045260246000fd5b50919050565b634e487b7160e01b600052601160045260246000fdfea26469706673582212208e4b0d2425b2b8b4e1a7b4b82a9f9c4e8d7a6b5c4f3e2d1a9b8c7f6e5d4c3b2a10064736f6c63430008040033"

// TokenDeployer handles token deployment operations
type TokenDeployer struct {
	ethClient *ethclient.Client
	logger    *logrus.Logger
	registry  *TokenRegistry
}

// NewTokenDeployer creates a new token deployer instance
func NewTokenDeployer(rpcURL string, logger *logrus.Logger) (*TokenDeployer, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum client: %v", err)
	}

	return &TokenDeployer{
		ethClient: client,
		logger:    logger,
		registry:  &TokenRegistry{Tokens: make(map[string]*TokenInfo)},
	}, nil
}

// ValidateDeployRequest validates token deployment request
func (td *TokenDeployer) ValidateDeployRequest(req *DeployRequest) error {
	// Validate token name
	if len(req.Name) < MinTokenNameLength || len(req.Name) > MaxTokenNameLength {
		return fmt.Errorf("token name must be between %d and %d characters", MinTokenNameLength, MaxTokenNameLength)
	}

	// Validate token symbol
	if len(req.Symbol) < MinTokenSymbolLength || len(req.Symbol) > MaxTokenSymbolLength {
		return fmt.Errorf("token symbol must be between %d and %d characters", MinTokenSymbolLength, MaxTokenSymbolLength)
	}

	// Validate decimals
	if req.Decimals < MinDecimals || req.Decimals > MaxDecimals {
		return fmt.Errorf("decimals must be between %d and %d", MinDecimals, MaxDecimals)
	}

	// Validate total supply
	totalSupply := new(big.Int)
	if _, ok := totalSupply.SetString(req.TotalSupply, 10); !ok {
		return errors.New("invalid total supply format")
	}

	maxSupply := new(big.Int)
	maxSupply.SetString(MaxTotalSupply, 10)
	if totalSupply.Cmp(maxSupply) > 0 {
		return errors.New("total supply exceeds maximum allowed")
	}

	// Validate owner address
	if !common.IsHexAddress(req.Owner) {
		return errors.New("invalid owner address format")
	}

	// Validate private key
	if len(req.PrivateKey) != 64 {
		return errors.New("invalid private key length")
	}

	// Validate network
	if req.Network != "ethereum" && req.Network != "goerli" && req.Network != "sepolia" {
		return errors.New("unsupported network, use: ethereum, goerli, or sepolia")
	}

	return nil
}

// DeployToken deploys a new ERC20 token to the blockchain
func (td *TokenDeployer) DeployToken(req *DeployRequest) (*DeploymentResult, error) {
	td.logger.WithFields(logrus.Fields{
		"name":         req.Name,
		"symbol":       req.Symbol,
		"total_supply": req.TotalSupply,
		"network":      req.Network,
	}).Info("Starting token deployment")

	// Validate request
	if err := td.ValidateDeployRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %v", err)
	}

	// Parse private key
	privateKey, err := crypto.HexToECDSA(req.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %v", err)
	}

	// Get public key and address for logging
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("invalid public key")
	}

	deployer := crypto.PubkeyToAddress(*publicKeyECDSA)
	td.logger.WithField("deployer", deployer.Hex()).Info("Deploying from address")

	// Get gas price for cost estimation
	gasPrice, err := td.ethClient.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %v", err)
	}

	// Get nonce for deployer address
	nonce, err := td.ethClient.PendingNonceAt(context.Background(), deployer)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %v", err)
	}

	// Get chain ID
	chainID, err := td.ethClient.NetworkID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %v", err)
	}

	// Create auth transactor with correct chain ID
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %v", err)
	}

	// Set transaction parameters
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)      // Token deployment doesn't send ether
	auth.GasLimit = uint64(3000000) // Set high gas limit for deployment
	auth.GasPrice = gasPrice

	td.logger.WithFields(logrus.Fields{
		"nonce":     nonce,
		"gas_price": gasPrice,
		"gas_limit": auth.GasLimit,
	}).Info("Preparing deployment transaction")

	// Parse total supply with decimals
	totalSupply := new(big.Int)
	if _, ok := totalSupply.SetString(req.TotalSupply, 10); !ok {
		return nil, errors.New("invalid total supply format")
	}

	// Prepare constructor parameters
	name := req.Name
	symbol := req.Symbol
	owner := common.HexToAddress(req.Owner)

	// Deploy contract using raw bytecode and constructor
	contractAddr, tx, err := td.deployContractWithConstructor(
		auth, privateKey, chainID, name, symbol, uint8(req.Decimals), totalSupply, owner)
	if err != nil {
		return nil, fmt.Errorf("failed to deploy contract: %v", err)
	}

	td.logger.WithFields(logrus.Fields{
		"contract_address": contractAddr.Hex(),
		"tx_hash":          tx.Hash().Hex(),
		"nonce":            nonce,
	}).Info("Contract deployment transaction sent")

	// Create token info
	tokenInfo := &TokenInfo{
		Name:         req.Name,
		Symbol:       req.Symbol,
		Decimals:     req.Decimals,
		TotalSupply:  req.TotalSupply,
		Owner:        req.Owner,
		ContractAddr: contractAddr.Hex(),
		TxHash:       tx.Hash().Hex(),
		Network:      req.Network,
		CreatedAt:    time.Now(),
		Status:       "pending",
	}

	// Wait for transaction receipt (with timeout)
	receipt, err := td.waitForTransaction(tx.Hash(), 5*time.Minute)
	if err != nil {
		td.logger.WithError(err).Error("Failed to get transaction receipt")
		tokenInfo.Status = "failed"
	} else if receipt.Status == types.ReceiptStatusSuccessful {
		tokenInfo.Status = "deployed"
		td.logger.WithFields(logrus.Fields{
			"contract_address": receipt.ContractAddress.Hex(),
			"gas_used":         receipt.GasUsed,
			"block_number":     receipt.BlockNumber,
		}).Info("Token deployment successful")
	} else {
		tokenInfo.Status = "failed"
		td.logger.Error("Token deployment failed in transaction")
	}

	// Add to registry
	td.registry.Tokens[strings.ToLower(contractAddr.Hex())] = tokenInfo

	// Calculate deployment cost
	deploymentCost := new(big.Int).Mul(gasPrice, big.NewInt(int64(receipt.GasUsed)))

	result := &DeploymentResult{
		TokenInfo:       tokenInfo,
		TransactionHash: tx.Hash().Hex(),
		ContractAddress: contractAddr.Hex(),
		GasUsed:         receipt.GasUsed,
		DeploymentCost:  deploymentCost.String(),
	}

	return result, nil
}

// GetTokenInfo retrieves token information by contract address
func (td *TokenDeployer) GetTokenInfo(contractAddress string) (*TokenInfo, error) {
	if !common.IsHexAddress(contractAddress) {
		return nil, errors.New("invalid contract address format")
	}

	tokenInfo, exists := td.registry.Tokens[strings.ToLower(contractAddress)]
	if !exists {
		return nil, errors.New("token not found in registry")
	}

	return tokenInfo, nil
}

// ListTokens returns all deployed tokens
func (td *TokenDeployer) ListTokens() []*TokenInfo {
	tokens := make([]*TokenInfo, 0, len(td.registry.Tokens))
	for _, token := range td.registry.Tokens {
		tokens = append(tokens, token)
	}
	return tokens
}

// GetTokenBalance retrieves token balance for an address
func (td *TokenDeployer) GetTokenBalance(contractAddress, holderAddress string) (*TokenBalance, error) {
	if !common.IsHexAddress(contractAddress) {
		return nil, errors.New("invalid contract address format")
	}

	if !common.IsHexAddress(holderAddress) {
		return nil, errors.New("invalid holder address format")
	}

	// Mock balance implementation
	tokenInfo, err := td.GetTokenInfo(contractAddress)
	if err != nil {
		return nil, err
	}

	// Return mock balance
	balance := &TokenBalance{
		Address:         holderAddress,
		ContractAddress: contractAddress,
		Balance:         "1000000", // Mock balance
		TokenInfo:       tokenInfo,
	}

	return balance, nil
}

// deployContractWithConstructor deploys a contract with constructor parameters
func (td *TokenDeployer) deployContractWithConstructor(
	auth *bind.TransactOpts, privateKey *ecdsa.PrivateKey, chainID *big.Int, name, symbol string, decimals uint8, totalSupply *big.Int, owner common.Address) (common.Address, *types.Transaction, error) {

	// Convert constructor parameters to ABI-encoded format
	// For simplicity, we'll use the bytecode directly with constructor parameters
	bytecode := common.FromHex(contractBytecode)

	// Create constructor data - this is a simplified version
	// In production, you would properly encode the constructor parameters using ABI
	deployData := append(bytecode, td.encodeConstructorParams(name, symbol, decimals, totalSupply, owner)...)

	// Estimate contract address
	contractAddr := crypto.CreateAddress(auth.From, auth.Nonce.Uint64())

	// Create deployment transaction using LegacyTx
	tx := types.NewTx(&types.LegacyTx{
		Nonce:    auth.Nonce.Uint64(),
		To:       nil, // Contract creation
		Value:    auth.Value,
		Gas:      auth.GasLimit,
		GasPrice: auth.GasPrice,
		Data:     deployData,
	})

	// Sign transaction with private key using passed chainID
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return common.Address{}, nil, fmt.Errorf("failed to sign transaction: %v", err)
	}

	// Send transaction
	err = td.ethClient.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return common.Address{}, nil, fmt.Errorf("failed to send transaction: %v", err)
	}

	return contractAddr, signedTx, nil
}

// encodeConstructorParams encodes constructor parameters (simplified version)
func (td *TokenDeployer) encodeConstructorParams(name, symbol string, decimals uint8, totalSupply *big.Int, owner common.Address) []byte {
	// This is a simplified encoding - in production you would use proper ABI encoding
	// For demonstration, we'll create basic parameter encoding
	data := make([]byte, 0)

	// Add name (simplified - would need proper string encoding)
	nameBytes := []byte(name)
	if len(nameBytes) > 32 {
		nameBytes = nameBytes[:32]
	}
	padding := make([]byte, 32-len(nameBytes))
	data = append(data, append(nameBytes, padding...)...)

	// Add symbol (simplified)
	symbolBytes := []byte(symbol)
	if len(symbolBytes) > 32 {
		symbolBytes = symbolBytes[:32]
	}
	symbolPadding := make([]byte, 32-len(symbolBytes))
	data = append(data, append(symbolBytes, symbolPadding...)...)

	// Add decimals (32 bytes)
	decimalsBytes := make([]byte, 32)
	decimalsBytes[31] = decimals
	data = append(data, decimalsBytes...)

	// Add total supply (32 bytes)
	totalSupplyBytes := make([]byte, 32)
	totalSupply.FillBytes(totalSupplyBytes)
	data = append(data, totalSupplyBytes...)

	// Add owner address (32 bytes with 12 bytes padding)
	ownerBytes := make([]byte, 32)
	copy(ownerBytes[12:], owner.Bytes())
	data = append(data, ownerBytes...)

	return data
}

// waitForTransaction waits for a transaction to be mined
func (td *TokenDeployer) waitForTransaction(txHash common.Hash, timeout time.Duration) (*types.Receipt, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timeout waiting for transaction %s", txHash.Hex())
		case <-ticker.C:
			receipt, err := td.ethClient.TransactionReceipt(ctx, txHash)
			if err == nil {
				return receipt, nil
			}
			// Continue waiting if receipt not found yet
		}
	}
}
