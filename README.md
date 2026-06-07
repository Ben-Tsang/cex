# CEX PRO

CEX PRO 是我做的一个中心化交易所 demo，主要用来练习交易系统相关的业务：现货交易、永续合约、资产账户、订单管理、消息中心和管理后台。

项目没有接入真实资金，也不是生产系统。重点是把一个交易所页面和后端链路尽量串起来，能看到行情、下单、撮合、成交、持仓、保证金、消息推送这些流程。

## 主要功能

### 现货交易

- 交易对列表与交易对详情
- K 线、成交量、24H ticker、订单簿、最新成交
- 限价单、市价单、买入、卖出、撤单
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

## 大概流程

现货下单时，会先校验交易对、价格、数量和余额，然后冻结资产，进入现货撮合引擎。订单成交后会生成成交记录，更新双方资产，并推送订单簿、最新成交、ticker 和用户订单状态。

永续合约下单时，会先校验合约配置、杠杆和保证金，计算风险预估，再冻结保证金和预估手续费。成交后会更新合约账户、单向持仓、盈亏、强平价和风险指标。

页面首次加载主要走 HTTP 请求，例如交易对、K 线历史、订单簿快照、最新成交、ticker、余额、委托和持仓。后续行情和用户状态变化走 WebSocket 推送。

## 页面截图

### 现货交易

![现货交易](docs/images/spot.png)

### 永续合约

![永续合约](docs/images/perpetual.png)

### 资产中心

![资产中心](docs/images/assets.png)

### 现货订单

![现货订单](docs/images/orders-spot.png)

### 永续合约订单

![永续合约订单](docs/images/orders-perpetual.png)

### 币种管理

![币种管理](docs/images/admin-coin.png)

### 现货交易对管理

![现货交易对管理](docs/images/admin-spot-pair.png)

### 永续合约管理

![永续合约管理](docs/images/admin-perpetual-pair.png)

### 保险基金

![保险基金](docs/images/insurance-fund.png)

### 风控中心

![风控中心](docs/images/risk-center.png)

### 管理员管理

![管理员管理](docs/images/admin-user.png)

### 消息中心

![消息中心](docs/images/notification-center.png)

## 说明

这是个人学习和作品展示项目，不用于真实交易。
