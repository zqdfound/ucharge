# USDT转账平台 + 数字货币发行平台

一个支持ERC20和TRC20协议的虚拟货币USDT集成转账平台，同时支持自定义数字货币发行功能，提供安全、便捷的Web界面和API接口。

## 🚀 功能特性

### 转账功能
- ✅ **多链支持**: 支持以太坊(ERC20)和波场(TRC20)网络
- ✅ **Web界面**: 美观易用的网页操作界面
- ✅ **API接口**: 完整的RESTful API支持
- ✅ **余额查询**: 实时查询ERC20和TRC20 USDT余额
- ✅ **交易状态**: 查询交易确认状态

### 数字货币发行功能 🪙
- ✅ **ERC20代币发行**: 一键发行符合ERC20标准的数字货币
- ✅ **智能合约部署**: 自动部署标准ERC20合约到以太坊网络
- ✅ **多网络支持**: 支持以太坊主网、Goerli和Sepolia测试网
- ✅ **代币管理**: 查看已发行代币列表和详细信息
- ✅ **余额查询**: 查询自定义代币的持有余额
- ✅ **安全验证**: 完整的参数验证和安全检查

### 安全特性
- ✅ **输入验证**: 地址格式、私钥验证、金额检查
- ✅ **速率限制**: 防止恶意请求攻击
- ✅ **安全头部**: 实现多种安全HTTP头部
- ✅ **错误处理**: 完善的错误捕获和日志记录

## 📋 系统要求

- Go 1.24+
- 以太坊RPC节点访问权限 (推荐使用Alchemy)
- 波场网络访问权限

## 🛠 安装和配置

### 1. 克隆项目
```bash
git clone <repository-url>
cd ucharge
```

### 2. 安装依赖
```bash
go mod download
```

### 3. 配置文件
复制并编辑配置文件:
```bash
cp config.yaml.example config.yaml
```

编辑 `config.yaml` 配置以下参数:
```yaml
ethereum:
  rpc_url: "https://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY"  # 你的以太坊RPC URL
  
tron:
  rpc_url: "grpc.trongrid.io:50051"  # 波场网络RPC
```

### 4. 编译运行
```bash
# 开发环境运行
go run main.go

# 生产环境编译
go build -o ucharge main.go
./ucharge
```

## 🌐 使用说明

### Web界面
启动服务后，访问 `http://localhost:8080` 使用Web界面:

#### 转账功能
1. **USDT转账**: 选择代币类型(ERC20/TRC20)，输入发送地址、接收地址、金额和私钥
2. **余额查询**: 输入钱包地址查询ERC20和TRC20 USDT余额
3. **交易状态**: 输入交易哈希查询交易确认状态

#### 数字货币发行功能 🪙
1. **代币发行**: 
   - 输入代币名称、符号、小数位数和总发行量
   - 选择部署网络（以太坊主网/测试网）
   - 提供所有者地址和部署私钥
   - 一键发行自定义ERC20代币

2. **代币管理**:
   - 查看所有已发行的代币列表
   - 查询代币详细信息和合约地址
   - 检查代币余额和持有情况

### API接口

#### 转账相关API
```bash
# 1. USDT转账
curl -X POST http://localhost:8080/api/transfer \
  -H "Content-Type: application/json" \
  -d '{
    "from": "0x...",
    "to": "0x...",
    "amount": "1000000",
    "token_type": "erc20",
    "private_key": "your_private_key"
  }'

# 2. 查询余额
curl -X POST http://localhost:8080/api/balance \
  -H "Content-Type: application/json" \
  -d '{"address": "0x..."}'

# 3. 查询交易状态
curl -X POST http://localhost:8080/api/transaction/status \
  -H "Content-Type: application/json" \
  -d '{
    "tx_hash": "0x...",
    "token_type": "erc20"
  }'
```

#### 代币发行相关API
```bash
# 1. 发行代币
curl -X POST http://localhost:8080/api/tokens/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Token",
    "symbol": "MTK", 
    "decimals": 18,
    "total_supply": "1000000",
    "owner": "0x...",
    "network": "ethereum",
    "private_key": "your_private_key"
  }'

# 2. 查询代币列表
curl http://localhost:8080/api/tokens/list

# 3. 查询代币信息
curl http://localhost:8080/api/tokens/0xContractAddress

# 4. 查询代币余额
curl -X POST http://localhost:8080/api/tokens/balance \
  -H "Content-Type: application/json" \
  -d '{
    "contract_address": "0x...",
    "holder_address": "0x..."
  }'
```

## 💰 合约地址

### USDT合约
- **ERC20 USDT**: `0xdAC17F958D2ee523a2206206994597C13D831ec7`
- **TRC20 USDT**: `TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t`

### 支持的代币发行网络
- **以太坊主网**: 实际部署，需要真实ETH作为Gas费
- **Goerli测试网**: 测试环境，使用测试ETH
- **Sepolia测试网**: 测试环境，使用测试ETH

## 🔒 安全注意事项

⚠️ **重要安全提醒**:

### 私钥安全
1. **私钥保护**: 
   - 永远不要在公共网络或不信任的环境中输入私钥
   - 建议在本地网络环境中使用
   - 使用完毕后清除浏览器缓存

2. **代币发行安全**:
   - 确保部署者地址有足够的ETH支付Gas费用
   - 仔细核对代币参数，部署后无法修改
   - 测试网先行验证，确认无误后再部署主网

### 网络环境
1. **生产环境建议启用HTTPS**
2. **使用防火墙限制访问**
3. **定期更新依赖包**

### 资金安全
1. **大额转账前先进行小额测试**
2. **仔细核对接收地址**
3. **确保网络连接稳定**

## 📁 项目结构

```
ucharge/
├── main.go                 # 主程序入口
├── config.yaml            # 配置文件
├── go.mod                 # Go模块文件
├── contracts/             # 智能合约
│   └── StandardERC20Token.sol
├── internal/              # 内部模块
│   ├── blockchain/        # 区块链交互
│   │   ├── types.go      # 数据类型定义
│   │   ├── ethereum.go   # 以太坊客户端
│   │   └── tron.go       # 波场客户端
│   ├── token/            # 代币发行模块
│   │   ├── types.go      # 代币类型定义
│   │   └── deployer.go   # 代币部署服务
│   ├── config/           # 配置管理
│   │   └── config.go     # 配置加载
│   ├── handler/          # HTTP处理器
│   │   ├── handler.go    # USDT转账API处理器
│   │   ├── token_handler.go # 代币发行API处理器
│   │   └── middleware.go # 中间件和验证
│   └── service/          # 业务逻辑
│       └── transfer.go   # 转账服务
└── web/                  # Web资源
    ├── static/           # 静态文件
    └── templates/        # HTML模板
        └── index.html    # 主页面
```

## 🎯 代币发行流程

### 1. 准备工作
- 准备部署者以太坊地址和私钥
- 确保地址中有足够的ETH支付Gas费用
- 决定代币参数（名称、符号、发行量等）

### 2. 发行代币
- 访问Web界面的"发行代币"标签页
- 填写代币基本信息
- 选择部署网络
- 提交发行请求

### 3. 部署确认
- 系统会返回合约地址和交易哈希
- 可以在区块链浏览器中查看部署状态
- 代币发行成功后即可进行转账操作

## 🐛 故障排除

### 常见问题

#### 转账相关
1. **连接失败**
   - 检查RPC节点URL是否正确
   - 确认网络连接正常
   - 验证API密钥是否有效

2. **交易失败**
   - 确认账户余额充足(包括Gas费)
   - 检查地址格式是否正确
   - 验证私钥是否匹配发送地址

#### 代币发行相关
1. **部署失败**
   - 确认部署者账户有足够的ETH
   - 检查网络选择是否正确
   - 验证代币参数是否符合规范

2. **合约验证失败**
   - 等待网络确认（通常需要几分钟）
   - 检查区块链浏览器中的交易状态
   - 确认没有网络拥堵导致的延迟

## 🔧 开发模式

启用调试日志:
```yaml
log:
  level: "debug"
```

运行测试:
```bash
go test ./...
```

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🤝 贡献

欢迎提交Issue和Pull Request来改进项目。

## ⚠️ 免责声明

本软件仅供学习和研究目的。使用本软件进行任何交易活动或代币发行时，请自行承担风险。开发者不对任何资金损失或法律责任负责。代币发行功能请遵守当地法律法规。