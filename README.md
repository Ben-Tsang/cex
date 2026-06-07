# CEX PRO

CEX PRO 是一个中心化交易所模拟系统，覆盖现货交易、永续合约、资产账户、订单管理、消息中心和管理后台等核心模块。项目重点展示交易系统的业务闭环：行情加载、订单簿、撮合、成交结算、持仓、保证金、风险预估、WebSocket 实时推送和后台配置。

本项目用于学习、作品展示和技术交流，不接入真实交易所资金，不用于生产交易。

## 功能概览

### 现货交易

- 交易对列表与交易对详情
- K 线、成交量、24H ticker、订单簿、最新成交
- 限价单、市价单
- 买入、卖出、撤单
- 当前委托、历史委托、成交明细
- HTTP 初始加载 + WebSocket 实时更新

### 永续合约

- 永续合约列表与合约配置
- 标记价格、指数价格、资金费率
- 合约订单簿、最新成交、K 线
- 开多、开空、限价、市价、逐仓、全仓、杠杆
- 只减仓、止盈止损、平仓
- 可用保证金、保证金划转、风险预估
- 单向持仓模式、持仓盈亏、强平价、强平距离
- 合约模拟下单与行情推送

### 资产与账户

- 用户注册、登录
- 管理员与普通用户菜单隔离
- 系统启动自动检查超级管理员
- 资产中心、测试充值、充值记录
- 现货余额与合约保证金划入划出
- 余额流水、冻结资产、可用资产

### 管理后台

- 币种管理
- 现货交易对管理
- 永续合约管理
- 管理员账号管理
- 保险基金管理
- 风控中心、风险事件、强平事件

### 消息中心

- 订单提交、成交、撤单等通知
- 未读消息统计
- 消息类型标记
- 登录后私有 WebSocket 推送

## 技术栈

### 前端

- React
- Vite
- Tailwind CSS
- daisyUI
- lightweight-charts
- Axios
- WebSocket

### 后端

- Go
- Gin
- GORM
- PostgreSQL
- Redis
- RabbitMQ
- InfluxDB
- Gorilla WebSocket

## 项目结构

```text
cex
├── cex-frontend
│   ├── src
│   │   ├── components
│   │   │   ├── Spot.jsx                 # 现货交易页
│   │   │   ├── Perpetual.jsx            # 永续合约交易页
│   │   │   ├── Assets.jsx               # 资产中心
│   │   │   ├── Orders.jsx               # 订单管理
│   │   │   ├── Header.jsx               # 顶部导航、登录、消息中心
│   │   │   └── Admin*.jsx               # 管理后台页面
│   │   ├── js
│   │   │   ├── api                      # HTTP API 封装
│   │   │   ├── websocket                # WebSocket 管理
│   │   │   └── utils                    # 工具函数
│   │   └── abi                          # 合约 ABI 示例
│   └── package.json
│
├── cex-backend
│   ├── cmd/server                       # 服务启动入口
│   ├── internal
│   │   ├── biz
│   │   │   ├── auth                     # 登录、注册、管理员账号
│   │   │   ├── asset                    # 币种、余额、充值
│   │   │   ├── notification             # 消息通知
│   │   │   ├── spot                     # 现货业务
│   │   │   └── perpetual                # 永续合约业务
│   │   ├── engine
│   │   │   └── core
│   │   │       ├── common               # 通用订单簿结构
│   │   │       ├── spot                 # 现货撮合引擎
│   │   │       └── perpetual            # 永续合约撮合引擎
│   │   ├── infra                        # 数据库、Redis、RabbitMQ、InfluxDB、日志
│   │   └── support                      # 中间件、路由、WebSocket、异步通知
│   └── go.mod
│
├── docs
│   └── business-flow.md                 # 业务流程说明
└── README.md
```

## 核心业务流程

### 现货交易流程

```mermaid
flowchart LR
  A["用户提交现货订单"] --> B["校验交易对、价格、数量、余额"]
  B --> C["冻结资产"]
  C --> D["进入现货撮合引擎"]
  D --> E{"是否成交"}
  E -->|未成交| F["进入当前委托"]
  E -->|成交| G["生成成交记录"]
  G --> H["更新买卖双方资产"]
  H --> I["更新订单状态"]
  I --> J["推送订单簿、成交、ticker、用户订单"]
```

### 永续合约流程

```mermaid
flowchart LR
  A["用户提交合约订单"] --> B["校验合约配置、杠杆、保证金"]
  B --> C["风险预估"]
  C --> D["冻结保证金和预估手续费"]
  D --> E["进入永续撮合引擎"]
  E --> F{"是否成交"}
  F -->|未成交| G["进入当前委托"]
  F -->|成交| H["生成成交记录"]
  H --> I["更新合约账户"]
  I --> J["更新单向持仓"]
  J --> K["计算盈亏、强平价、风险指标"]
  K --> L["推送行情、订单、持仓和消息"]
```

## 实时数据设计

页面初始化使用 HTTP 拉取快照数据：

- 交易对或合约列表
- K 线历史数据
- 订单簿快照
- 最新成交
- ticker
- 用户余额、委托、持仓

实时变化使用 WebSocket 推送：

- 订单簿增量
- 最新成交
- ticker
- K 线
- 用户订单更新
- 用户持仓更新
- 消息通知

前端会对 HTTP 初始化和 WebSocket 推送做合并处理，避免刷新时只能等待推送，也避免初始化期间推送数据丢失。

## 本地运行

### 前置依赖

- Node.js
- Go
- PostgreSQL
- Redis
- RabbitMQ
- InfluxDB

### 后端配置

本地真实配置文件不应提交到仓库。可以复制示例配置后按本地环境修改：

```bash
cd cex-backend
copy config.example.yml config.yml
```

### 启动后端

```bash
cd cex-backend
go mod download
go run ./cmd/server
```

### 启动前端

```bash
cd cex-frontend
npm install
npm run dev
```

## 测试

后端核心测试：

```bash
cd cex-backend
go test ./...
```

前端构建检查：

```bash
cd cex-frontend
npm run build
```

部分数据库链路测试默认跳过，避免误写开发库。需要显式配置测试库 DSN，并确保数据库名包含 `test`：

```powershell
$env:CEX_TEST_DATABASE_DSN="host=127.0.0.1 user=postgres password=change_me dbname=cex_backend_test port=5432 sslmode=disable TimeZone=Asia/Shanghai"
go test ./internal/biz/perpetual/service
```

更多说明见：[永续合约测试说明](cex-backend/docs/perpetual-testing.md)

## 页面截图

截图建议放在 `docs/images` 目录，并在这里补充展示。

```text
docs/images/spot.png
docs/images/perpetual.png
docs/images/assets.png
docs/images/orders.png
docs/images/admin-pair.png
docs/images/risk-center.png
```

## 安全说明

- `cex-backend/config.yml` 为本地真实配置文件，不提交到仓库。
- `.env`、`.env.local`、日志、构建产物和本地工具配置不提交到仓库。
- 公开仓库只保留示例配置，例如 `config.example.yml` 和 `.env.example`。
- 数据库密码、Redis 密码、RabbitMQ 密码、InfluxDB Token 必须使用本地配置文件维护。
- 本项目仅用于学习和作品展示，不应用于真实生产交易。

## 许可证

本项目仅用于个人学习、技术交流和作品展示。未经授权，请勿用于商业用途。
