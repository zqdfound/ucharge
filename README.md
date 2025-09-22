# USDT转账平台 (USDT Transfer Platform)

一个支持ERC20和TRC20协议的虚拟货币USDT集成转账平台，提供安全、便捷的Web界面和API接口。

## 🚀 功能特性

- ✅ **多链支持**: 支持以太坊(ERC20)和波场(TRC20)网络
- ✅ **Web界面**: 美观易用的网页操作界面
- ✅ **API接口**: 完整的RESTful API支持
- ✅ **安全验证**: 地址格式验证、私钥验证、金额检查
- ✅ **余额查询**: 实时查询ERC20和TRC20 USDT余额
- ✅ **交易状态**: 查询交易确认状态
- ✅ **错误处理**: 完善的错误处理和日志记录
- ✅ **安全防护**: 速率限制、安全头部、输入验证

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

1. **转账功能**: 选择代币类型(ERC20/TRC20)，输入发送地址、接收地址、金额和私钥
2. **余额查询**: 输入钱包地址查询ERC20和TRC20 USDT余额
3. **交易状态**: 输入交易哈希查询交易确认状态

### API接口

#### 1. 转账
```bash
curl -X POST http://localhost:8080/api/transfer \
  -H "Content-Type: application/json" \
  -d '{
    "from": "0x...",
    "to": "0x...",
    "amount": "1000000",
    "token_type": "erc20",
    "private_key": "your_private_key"
  }'
```

#### 2. 查询余额
```bash
curl -X POST http://localhost:8080/api/balance \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0x..."
  }'
```

#### 3. 查询交易状态
```bash
curl -X POST http://localhost:8080/api/transaction/status \
  -H "Content-Type: application/json" \
  -d '{
    "tx_hash": "0x...",
    "token_type": "erc20"
  }'
```

## 💰 USDT合约地址

- **ERC20 USDT**: `0xdAC17F958D2ee523a2206206994597C13D831ec7`
- **TRC20 USDT**: `TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t`

## 🔒 安全注意事项

⚠️ **重要安全提醒**:

1. **私钥安全**: 
   - 永远不要在公共网络或不信任的环境中输入私钥
   - 建议在本地网络环境中使用
   - 使用完毕后清除浏览器缓存

2. **网络环境**:
   - 生产环境建议启用HTTPS
   - 使用防火墙限制访问
   - 定期更新依赖包

3. **资金安全**:
   - 大额转账前先进行小额测试
   - 仔细核对接收地址
   - 确保网络连接稳定

## 📁 项目结构

```
ucharge/
├── main.go                 # 主程序入口
├── config.yaml            # 配置文件
├── go.mod                 # Go模块文件
├── internal/              # 内部模块
│   ├── blockchain/        # 区块链交互
│   │   ├── types.go      # 数据类型定义
│   │   ├── ethereum.go   # 以太坊客户端
│   │   └── tron.go       # 波场客户端
│   ├── config/           # 配置管理
│   │   └── config.go     # 配置加载
│   ├── handler/          # HTTP处理器
│   │   ├── handler.go    # API处理器
│   │   └── middleware.go # 中间件和验证
│   └── service/          # 业务逻辑
│       └── transfer.go   # 转账服务
└── web/                  # Web资源
    ├── static/           # 静态文件
    └── templates/        # HTML模板
        └── index.html    # 主页面
```

## 🐛 故障排除

### 常见问题

1. **连接失败**
   - 检查RPC节点URL是否正确
   - 确认网络连接正常
   - 验证API密钥是否有效

2. **交易失败**
   - 确认账户余额充足(包括Gas费)
   - 检查地址格式是否正确
   - 验证私钥是否匹配发送地址

3. **余额显示为0**
   - 确认地址格式正确
   - 检查是否为正确的网络(主网/测试网)
   - 验证RPC节点连接状态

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

本软件仅供学习和研究目的。使用本软件进行任何交易活动时，请自行承担风险。开发者不对任何资金损失负责。