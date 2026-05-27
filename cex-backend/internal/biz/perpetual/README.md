# 永续合约后端组件目录

这个目录先作为永续合约业务的目标组织结构，后续逐步把现有 `service/perpetual_*.go` 中的逻辑迁移进来。

```text
perpetual/
  account/      保证金账户中心：可用保证金、冻结保证金、持仓保证金、划入划出、资金流水。
  funding/      资金费率中心：资金费率计算、定时收付、多空资金费结算。
  order/        订单中心：下单校验、冻结保证金、提交撮合、撤单、订单状态流转。
  position/     仓位中心：开仓、加仓、减仓、平仓、均价、已实现/未实现盈亏。
  risk/         风控中心：保证金率、强平价、强平检测、高风险下单限制。
  settlement/   结算中心：消费撮合成交事件，更新账户、仓位、手续费、资金流水。
```

撮合引擎已经放在：

```text
internal/engine/core/common      公共订单簿和撮合基础能力
internal/engine/core/spot        现货撮合引擎
internal/engine/core/perpetual   永续合约撮合引擎
```

建议迁移顺序：

```text
1. settlement 结算中心
2. position 仓位中心
3. account 保证金账户中心
4. order 订单中心
5. risk 风控中心
6. funding 资金费率中心
```

