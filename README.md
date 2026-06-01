# CEX PRO

CEX PRO 是一个面向求职展示的中心化交易所模拟系统，覆盖现货交易、永续合约、资产账户、订单管理和管理端风控。项目重点不是接入真实交易所资金，而是用相对完整的业务链路展示交易系统的核心能力：订单簿、撮合、结算、持仓、保证金、风险预估、WebSocket 实时推送和后台配置。

## 核心亮点

- 现货交易闭环：限价/市价委托、订单簿撮合、成交记录、当前委托、历史委托、资产余额变动。
- 永续合约闭环：合约下单、杠杆、保证金、单向持仓、平仓、盈亏、当前强平距离、风险等级。
- 撮合引擎：现货和永续合约分别维护订单簿，支持成交、部分成交、挂单和撤单状态流转。
- 实时数据：HTTP 初始化数据，WebSocket 推送订单簿、成交、行情、K 线和订单更新。
- 风控设计：下单前风险预估、动态强平距离、风控中心、强平事件和保险基金流水。
- 管理端：币种、现货交易对、永续合约、用户、保险基金、风控中心等后台管理能力。

## 技术栈

### 前端

- React 19
- Vite
- Tailwind CSS / daisyUI
- lightweight-charts
- Axios
- WebSocket client

### 后端

- Go
- Gin
- GORM
- PostgreSQL
- Redis
- RabbitMQ
- InfluxDB
- Gorilla WebSocket

## 业务模块

```text
cex-frontend
  src/components
    Spot.jsx                 现货交易页面
    Perpetual.jsx            永续合约交易页面
    Assets.jsx               资产中心
    Orders.jsx               订单管理
    Admin*.jsx               管理端页面

cex-backend
  internal/engine/core
    common                   公共订单簿能力
    spot                     现货撮合引擎
    perpetual                永续合约撮合引擎

  internal/biz/spot
    service                  现货下单、撮合结算、行情服务

  internal/biz/perpetual
    service                  永续合约订单、持仓、账户、风控、保险基金等服务
    repo                     永续合约数据访问层
    router / handler         HTTP API 路由和处理器
```

## 永续合约业务闭环

永续合约是本项目最能体现业务理解的部分。核心流程如下：

```mermaid
flowchart LR
  A["填写合约订单"] --> B["前端风险预估"]
  B --> C["后端校验保证金/参数"]
  C --> D["进入永续撮合引擎"]
  D --> E{"是否成交"}
  E -->|未成交| F["进入当前委托"]
  E -->|成交| G["生成成交记录"]
  G --> H["更新保证金账户"]
  H --> I["更新单向持仓"]
  I --> J["计算盈亏/强平风险"]
  J --> K["WebSocket 推送前端"]
```

当前项目采用单向持仓模型：同一用户同一合约只保留一个净方向仓位。反向下单会优先减少或平掉已有仓位，超过部分再反向开仓。这个模型能覆盖开仓、加仓、减仓、平仓、反向开仓和已实现盈亏处理，同时复杂度适合求职项目展示。

更完整的业务说明见：[业务闭环说明](docs/business-flow.md)

## 风控与保险基金

项目中风控和保险基金不是摆设，而是围绕永续合约风险链路设计：

- 用户侧：下单前展示保证金、剩余可用、预估强平价、当前强平距离和风险等级。
- 持仓侧：根据标记价动态计算未实现盈亏、ROE 和强平距离。
- 管理侧：风控中心展示风险持仓、ADL 分档、风控事件和系统建议。
- 保险基金：用于模拟强平后的系统风险缓冲，记录注入、收入、支出和强平相关流水。

## 实时数据设计

页面初始化使用 HTTP 获取完整快照：

- 合约/交易对配置
- 行情摘要
- 订单簿
- 最新成交
- K 线
- 当前委托/历史委托
- 持仓和账户

实时变化使用 WebSocket 推送：

- `perpetual_depth`：永续订单簿
- `perpetual_trade`：永续最新成交
- `perpetual_ticker`：永续行情摘要
- `perpetual_kline`：永续 K 线
- `perpetual_order_update`：订单和持仓更新

这种 HTTP + WebSocket 的组合接近主流交易系统：HTTP 保证页面可恢复，WebSocket 保证实时性。

## 本地运行

### 前端

```bash
cd cex-frontend
npm install
npm run dev
```

### 后端

```bash
cd cex-backend
go mod download
go run ./cmd/server
```

后端依赖 PostgreSQL、Redis、RabbitMQ 和 InfluxDB。具体连接信息在 `cex-backend/config.yml` 中配置。

## 测试

永续合约 service 层包含核心计算和链路测试：

```bash
cd cex-backend
go test ./internal/biz/perpetual/service
```

数据库链路测试默认跳过，需要显式配置测试数据库 DSN：

```powershell
$env:CEX_TEST_DATABASE_DSN="host=127.0.0.1 user=postgres password=123456 dbname=cex_backend_test port=5432 sslmode=disable TimeZone=Asia/Shanghai"
go test ./internal/biz/perpetual/service
```

更多说明见：[永续合约测试说明](cex-backend/docs/perpetual-testing.md)

## 项目取舍

为了让项目适合作为求职作品，当前实现做了有意识的取舍：

- 保留交易业务闭环，但不追求真实交易所级别的全部细节。
- 强平价和风险等级采用可解释的估算模型，重点体现业务理解。
- 标记价在没有独立推送时由最新成交价近似驱动，保证风险数据动态变化。
- 优先实现单向持仓模型，避免双向持仓带来的复杂度过高。
- 管理端保留风控和保险基金概念，用于展示系统级风险思路。

## 面试讲解建议

可以按下面顺序介绍项目：

1. 先讲现货撮合：订单簿、成交、资产结算。
2. 再讲永续扩展：保证金、杠杆、单向持仓、强平风险。
3. 说明订单从下单到撮合、成交、持仓更新、平仓的完整链路。
4. 说明 HTTP 初始化和 WebSocket 推送如何保证页面实时性。
5. 说明管理端如何配置合约、观察风控事件和保险基金流水。
6. 最后说明项目取舍：不是简单 demo，也没有过度模拟真实交易所全部规则。

