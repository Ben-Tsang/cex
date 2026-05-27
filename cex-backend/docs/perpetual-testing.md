# 永续合约测试说明

## 普通单元测试

普通测试不需要启动后端服务，也不需要数据库。

```powershell
go test ./internal/biz/perpetual/service
```

这类测试只验证永续合约的纯计算逻辑，例如：

- 开仓均价
- 有效杠杆
- 强平价
- 未实现盈亏
- 部分平仓释放保证金
- 已实现盈亏

它的执行方式是：测试代码先构造一组输入数据，再调用真实计算函数，然后检查计算结果是否符合预期。

## 数据库链路测试

数据库链路测试会真实连接 PostgreSQL，并写入测试数据。它用于验证：

- 合约配置是否能读取
- 合约账户是否能扣减保证金
- 市价开仓订单是否能落库
- 成交记录是否能生成
- 仓位是否能生成
- 市价只减仓平仓后，仓位、保证金、已实现盈亏是否正确更新

为了避免误写开发库，该测试默认跳过。只有显式设置 `CEX_TEST_DATABASE_DSN` 才会运行，并且数据库名必须包含 `test`。

示例：

```powershell
$env:CEX_TEST_DATABASE_DSN="host=127.0.0.1 user=postgres password=123456 dbname=cex_backend_test port=5432 sslmode=disable TimeZone=Asia/Shanghai"
go test ./internal/biz/perpetual/service
```

当前链路测试文件：

```text
internal/biz/perpetual/service/perpetual_order_integration_test.go
```

## 是否需要完整运行项目

不需要。

`go test` 会直接调用 service/repo/model 代码，自己创建测试数据，不需要启动 Gin、WebSocket、前端、Redis 或 InfluxDB。

但是数据库链路测试需要 PostgreSQL，因为它要真实建表、写订单、写成交、写仓位、写资金流水。
