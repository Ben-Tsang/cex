package model

import (
	"time"

	"gorm.io/gorm"
)

// PerpetualOrderSide 表示永续合约委托方向。
type PerpetualOrderSide string

// PerpetualOrderType 表示永续合约委托类型。
type PerpetualOrderType string

// PerpetualPositionSide 表示永续合约持仓方向。
type PerpetualPositionSide string

// PerpetualMarginMode 表示永续合约保证金模式。
type PerpetualMarginMode string

// PerpetualOrderStatus 表示永续合约委托状态。
type PerpetualOrderStatus int

// PerpetualFlowType 表示永续合约资金流水类型。
type PerpetualFlowType string

// PerpetualTriggerType 表示永续合约条件单类型。
type PerpetualTriggerType string

// PerpetualTriggerStatus 表示永续合约条件单状态。
type PerpetualTriggerStatus int

const (
	PerpetualOrderSideBuy  PerpetualOrderSide = "buy"  // 买入方向，通常用于开多或平空。
	PerpetualOrderSideSell PerpetualOrderSide = "sell" // 卖出方向，通常用于开空或平多。

	PerpetualOrderTypeLimit  PerpetualOrderType = "limit"  // 限价委托，用户指定委托价格。
	PerpetualOrderTypeMarket PerpetualOrderType = "market" // 市价委托，按当前盘口可成交价格立即成交。

	PerpetualPositionSideLong  PerpetualPositionSide = "long"  // 多仓方向，看涨时持有。
	PerpetualPositionSideShort PerpetualPositionSide = "short" // 空仓方向，看跌时持有。

	PerpetualMarginModeIsolated PerpetualMarginMode = "isolated" // 逐仓模式，单个仓位独立使用保证金。
	PerpetualMarginModeCross    PerpetualMarginMode = "cross"    // 全仓模式，账户可用保证金共同承担风险。

	PerpetualOrderStatusWaiting   PerpetualOrderStatus = 0 // 等待成交，订单仍在当前委托中。
	PerpetualOrderStatusPartial   PerpetualOrderStatus = 1 // 部分成交，订单仍有剩余数量可继续成交或撤单。
	PerpetualOrderStatusCompleted PerpetualOrderStatus = 2 // 完全成交，订单进入历史委托。
	PerpetualOrderStatusCanceled  PerpetualOrderStatus = 3 // 已撤销，订单进入历史委托。

	PerpetualFlowMarginFreeze   PerpetualFlowType = "margin_freeze"   // 保证金冻结流水，通常由开仓委托产生。
	PerpetualFlowMarginRelease  PerpetualFlowType = "margin_release"  // 保证金释放流水，通常由撤单、平仓或强平产生。
	PerpetualFlowRealizedPnl    PerpetualFlowType = "realized_pnl"    // 已实现盈亏流水，通常由平仓结算产生。
	PerpetualFlowFee            PerpetualFlowType = "fee"             // 交易手续费流水。
	PerpetualFlowFundingFee     PerpetualFlowType = "funding_fee"     // 资金费流水。
	PerpetualFlowLiquidationFee PerpetualFlowType = "liquidation_fee" // 强平费用流水。
	PerpetualFlowTransferIn     PerpetualFlowType = "transfer_in"     // 现货账户划入合约账户的保证金流水。
	PerpetualFlowTransferOut    PerpetualFlowType = "transfer_out"    // 合约账户划出现货账户的保证金流水。

	PerpetualTriggerTakeProfit PerpetualTriggerType = "take_profit" // 止盈条件单，价格到达盈利目标后触发平仓。
	PerpetualTriggerStopLoss   PerpetualTriggerType = "stop_loss"   // 止损条件单，价格到达亏损边界后触发平仓。

	PerpetualTriggerStatusWaiting   PerpetualTriggerStatus = 0 // 等待触发。
	PerpetualTriggerStatusTriggered PerpetualTriggerStatus = 1 // 已触发并生成平仓委托。
	PerpetualTriggerStatusCanceled  PerpetualTriggerStatus = 2 // 已取消。
)

// IsOpen 判断委托状态是否仍属于当前委托。
func (s PerpetualOrderStatus) IsOpen() bool {
	return s == PerpetualOrderStatusWaiting || s == PerpetualOrderStatusPartial
}

// PerpetualContract 是永续合约配置表。
// 该表描述一个可交易合约的基础配置，例如交易对、结算币、精度、最小下单额、最大杠杆和手续费。
type PerpetualContract struct {
	gorm.Model
	Symbol                string  `gorm:"size:30;uniqueIndex;not null" json:"symbol"`        // 合约交易对名称，例如 BTCUSDT。
	Name                  string  `gorm:"size:50;not null;default:''" json:"name"`           // 合约展示名称，例如 BTC/USDT。
	BaseCoin              string  `gorm:"size:20;not null" json:"baseCoin"`                  // 基础币种，例如 BTCUSDT 中的 BTC。
	QuoteCoin             string  `gorm:"size:20;not null" json:"quoteCoin"`                 // 计价币种，例如 BTCUSDT 中的 USDT。
	SettleCoin            string  `gorm:"size:20;not null;default:'USDT'" json:"settleCoin"` // 结算币种，U 本位合约通常为 USDT。
	PricePrecision        int     `gorm:"default:2" json:"pricePrecision"`                   // 价格精度，用于限制委托价格的小数位。
	AmountPrecision       int     `gorm:"default:4" json:"amountPrecision"`                  // 数量精度，用于限制下单数量的小数位。
	MinAmount             float64 `gorm:"default:0.001" json:"minAmount"`                    // 最小下单数量。
	MinNotional           float64 `gorm:"default:5" json:"minNotional"`                      // 最小名义价值，通常等于价格乘以数量的最小限制。
	MaxLeverage           int     `gorm:"default:100" json:"maxLeverage"`                    // 该合约允许的最大杠杆倍数。
	MaintenanceMarginRate float64 `gorm:"default:0.005" json:"maintenanceMarginRate"`        // 维持保证金率，用于风险预估和强平计算。
	MakerFeeRate          float64 `gorm:"default:0.0002" json:"makerFeeRate"`                // 挂单成交手续费率。
	TakerFeeRate          float64 `gorm:"default:0.0005" json:"takerFeeRate"`                // 吃单成交手续费率。
	FundingIntervalHours  int     `gorm:"default:8" json:"fundingIntervalHours"`             // 资金费率结算间隔，主流交易所通常为 8 小时。
	Status                int     `gorm:"default:1" json:"status"`                           // 合约状态，1 表示启用，0 表示停用。
	Sort                  int     `gorm:"default:0" json:"sort"`                             // 后台展示排序值，数值越大越靠前。
}

// PerpetualAccount 是永续合约账户表。
// 该表记录用户合约钱包余额、可用保证金、冻结保证金、持仓保证金和盈亏汇总。
type PerpetualAccount struct {
	gorm.Model
	UserID          uint64  `gorm:"uniqueIndex;not null" json:"userId"`                // 账户所属用户 ID，每个用户对应一个合约账户。
	SettleCoin      string  `gorm:"size:20;not null;default:'USDT'" json:"settleCoin"` // 合约账户的结算币种，当前按 USDT 账户设计。
	WalletBalance   float64 `gorm:"default:0" json:"walletBalance"`                    // 合约钱包总余额。
	AvailableMargin float64 `gorm:"default:0" json:"availableMargin"`                  // 可用保证金，可用于新开仓或追加保证金。
	FrozenMargin    float64 `gorm:"default:0" json:"frozenMargin"`                     // 委托冻结保证金，主要来自未成交的开仓委托。
	PositionMargin  float64 `gorm:"default:0" json:"positionMargin"`                   // 持仓占用保证金。
	RealizedPnl     float64 `gorm:"default:0" json:"realizedPnl"`                      // 累计已实现盈亏。
	FundingFee      float64 `gorm:"default:0" json:"fundingFee"`                       // 累计资金费用，正数表示收入，负数表示支出。
	Fee             float64 `gorm:"default:0" json:"fee"`                              // 累计交易手续费。
}

// PerpetualOrder 是永续合约委托表。
// 该表记录用户开仓、平仓、限价、市价、止盈止损等委托的完整状态。
type PerpetualOrder struct {
	gorm.Model
	OrderNo         string                `gorm:"size:50;uniqueIndex;not null" json:"orderNo"` // 业务订单号，用于对外展示和排查问题。
	UserID          uint64                `gorm:"index;not null" json:"userId"`                // 下单用户 ID。
	Symbol          string                `gorm:"size:30;index;not null" json:"symbol"`        // 合约交易对名称，例如 BTCUSDT。
	Side            PerpetualOrderSide    `gorm:"size:10;not null" json:"side"`                // 委托买卖方向，buy 通常用于开多或平空，sell 通常用于开空或平多。
	Type            PerpetualOrderType    `gorm:"size:20;not null" json:"type"`                // 委托类型，例如限价单或市价单。
	PositionSide    PerpetualPositionSide `gorm:"size:10;not null" json:"positionSide"`        // 仓位方向，long 表示多仓，short 表示空仓。
	MarginMode      PerpetualMarginMode   `gorm:"size:20;not null" json:"marginMode"`          // 保证金模式，isolated 表示逐仓，cross 表示全仓。
	ReduceOnly      bool                  `gorm:"default:false" json:"reduceOnly"`             // 是否只允许减少仓位，常用于平仓保护。
	Price           float64               `gorm:"default:0" json:"price"`                      // 委托价格，市价单可为 0。
	Amount          float64               `gorm:"not null" json:"amount"`                      // 委托数量，单位为基础币数量。
	Notional        float64               `gorm:"default:0" json:"notional"`                   // 委托名义价值，通常等于成交参考价乘以数量。
	Leverage        int                   `gorm:"not null" json:"leverage"`                    // 下单使用的杠杆倍数。
	DealAmount      float64               `gorm:"default:0" json:"dealAmount"`                 // 已成交数量。
	DealValue       float64               `gorm:"default:0" json:"dealValue"`                  // 已成交金额，等于成交价乘以成交数量的累计值。
	Margin          float64               `gorm:"default:0" json:"margin"`                     // 该委托占用或冻结的初始保证金。
	Fee             float64               `gorm:"default:0" json:"fee"`                        // 该委托累计产生的手续费。
	TakeProfitPrice float64               `gorm:"default:0" json:"takeProfitPrice"`            // 止盈触发价格，0 表示未设置。
	StopLossPrice   float64               `gorm:"default:0" json:"stopLossPrice"`              // 止损触发价格，0 表示未设置。
	Status          PerpetualOrderStatus  `gorm:"default:0" json:"status"`                     // 委托状态，包括等待成交、部分成交、完全成交和已撤销。
}

// IsOpen 判断该委托是否仍然挂在当前委托列表中。
func (o *PerpetualOrder) IsOpen() bool {
	return o.Status.IsOpen()
}

// RemainingAmount 返回委托剩余未成交数量。
func (o *PerpetualOrder) RemainingAmount() float64 {
	remain := o.Amount - o.DealAmount
	if remain < 0 {
		return 0
	}
	return remain
}

// PerpetualTrade 是永续合约成交表。
// 该表记录撮合产生的每一笔成交明细，包括成交价、成交数量、买卖双方订单和手续费。
type PerpetualTrade struct {
	gorm.Model
	Symbol      string  `gorm:"size:30;index;not null" json:"symbol"` // 合约交易对名称，例如 BTCUSDT。
	Side        string  `gorm:"size:10;index" json:"side"`            // 主动成交方向，buy 表示主动买入，sell 表示主动卖出。
	Price       float64 `gorm:"not null" json:"price"`                // 成交价格。
	Amount      float64 `gorm:"not null" json:"amount"`               // 成交数量，单位为基础币数量。
	Notional    float64 `gorm:"not null" json:"notional"`             // 成交名义价值，等于成交价乘以成交数量。
	BuyOrderID  uint    `gorm:"index" json:"buyOrderId"`              // 买方委托 ID。
	SellOrderID uint    `gorm:"index" json:"sellOrderId"`             // 卖方委托 ID。
	BuyerID     uint64  `gorm:"index" json:"buyerId"`                 // 买方用户 ID。
	SellerID    uint64  `gorm:"index" json:"sellerId"`                // 卖方用户 ID。
	Fee         float64 `gorm:"default:0" json:"fee"`                 // 该笔成交产生的总手续费。
}

// PerpetualPosition 是永续合约持仓表。
// 当前业务采用单向持仓模式：同一用户同一合约只允许存在一个非零方向仓位。
// 该表记录用户在某个合约方向上的当前仓位、开仓均价、保证金、未实现盈亏和强平价。
type PerpetualPosition struct {
	gorm.Model
	UserID            uint64                `gorm:"uniqueIndex:idx_perpetual_position;not null" json:"userId"`               // 持仓所属用户 ID。
	Symbol            string                `gorm:"size:30;uniqueIndex:idx_perpetual_position;not null" json:"symbol"`       // 合约交易对名称，例如 BTCUSDT。
	PositionSide      PerpetualPositionSide `gorm:"size:10;uniqueIndex:idx_perpetual_position;not null" json:"positionSide"` // 持仓方向，long 表示多仓，short 表示空仓。
	MarginMode        PerpetualMarginMode   `gorm:"size:20;not null" json:"marginMode"`                                      // 保证金模式，isolated 表示逐仓，cross 表示全仓。
	Leverage          int                   `gorm:"not null" json:"leverage"`                                                // 该持仓当前使用的杠杆倍数。
	Amount            float64               `gorm:"not null" json:"amount"`                                                  // 当前持仓数量，单位为基础币数量。
	EntryPrice        float64               `gorm:"not null" json:"entryPrice"`                                              // 持仓开仓均价。
	MarkPrice         float64               `gorm:"default:0" json:"markPrice"`                                              // 当前标记价格，用于计算未实现盈亏和强平风险。
	PositionNotional  float64               `gorm:"default:0" json:"positionNotional"`                                       // 当前持仓名义价值。
	PositionMargin    float64               `gorm:"default:0" json:"positionMargin"`                                         // 当前持仓占用保证金。
	UnrealizedPnl     float64               `gorm:"default:0" json:"unrealizedPnl"`                                          // 当前未实现盈亏。
	RealizedPnl       float64               `gorm:"default:0" json:"realizedPnl"`                                            // 该持仓累计已实现盈亏。
	LiquidationPrice  float64               `gorm:"default:0" json:"liquidationPrice"`                                       // 预估强平价格。
	MaintenanceMargin float64               `gorm:"default:0" json:"maintenanceMargin"`                                      // 维持该持仓所需的最低保证金。
}

// PerpetualBalanceFlow 是永续合约资金流水表。
// 该表记录保证金冻结、保证金释放、手续费、资金费、已实现盈亏和强平费用等资金变化。
type PerpetualBalanceFlow struct {
	gorm.Model
	UserID       uint64            `gorm:"index;not null" json:"userId"`                      // 资金流水所属用户 ID。
	Symbol       string            `gorm:"size:30;index" json:"symbol"`                       // 关联的合约交易对，账户划转类流水可以为空。
	SettleCoin   string            `gorm:"size:20;not null;default:'USDT'" json:"settleCoin"` // 流水结算币种，当前主要为 USDT。
	FlowType     PerpetualFlowType `gorm:"size:30;not null" json:"flowType"`                  // 流水类型，例如保证金冻结、手续费、资金费、已实现盈亏。
	Amount       float64           `gorm:"not null" json:"amount"`                            // 本次流水变化金额，正数表示增加，负数表示减少。
	BeforeAmount float64           `gorm:"default:0" json:"beforeAmount"`                     // 变动前金额快照。
	AfterAmount  float64           `gorm:"default:0" json:"afterAmount"`                      // 变动后金额快照。
	RefType      string            `gorm:"size:30;default:''" json:"refType"`                 // 关联业务类型，例如 order、trade、funding。
	RefID        uint              `gorm:"default:0" json:"refId"`                            // 关联业务记录 ID。
	Remark       string            `gorm:"size:255;default:''" json:"remark"`                 // 资金流水备注，方便后台排查和展示。
}

// PerpetualTriggerOrder 是永续合约止盈止损条件单表。
// 条件单不会直接进入订单簿，只有行情价格达到触发价时，才会生成一笔只减仓市价平仓委托。
type PerpetualTriggerOrder struct {
	gorm.Model
	UserID         uint64                 `gorm:"index;not null" json:"userId"`               // 条件单所属用户 ID。
	Symbol         string                 `gorm:"size:30;index;not null" json:"symbol"`       // 合约交易对名称，例如 BTCUSDT。
	PositionSide   PerpetualPositionSide  `gorm:"size:10;index;not null" json:"positionSide"` // 要保护的仓位方向，long 表示多仓，short 表示空仓。
	TriggerType    PerpetualTriggerType   `gorm:"size:20;index;not null" json:"triggerType"`  // 条件单类型，take_profit 表示止盈，stop_loss 表示止损。
	TriggerPrice   float64                `gorm:"not null" json:"triggerPrice"`               // 触发价格。
	Amount         float64                `gorm:"not null" json:"amount"`                     // 触发后需要平仓的数量。
	SourceOrderID  uint                   `gorm:"index;not null" json:"sourceOrderId"`        // 生成该条件单的开仓委托 ID。
	TriggerOrderID uint                   `gorm:"default:0;index" json:"triggerOrderId"`      // 触发后生成的平仓委托 ID。
	Status         PerpetualTriggerStatus `gorm:"default:0;index" json:"status"`              // 条件单状态。
	TriggeredPrice float64                `gorm:"default:0" json:"triggeredPrice"`            // 实际触发时的行情价格。
	TriggeredAt    *time.Time             `json:"triggeredAt"`                                // 实际触发时间。
	Remark         string                 `gorm:"size:255;default:''" json:"remark"`          // 条件单备注。
}

// PerpetualFundingRate 是永续合约资金费率表。
// 该表记录每个合约在各结算周期的资金费率、标记价格、指数价格和结算状态。
type PerpetualFundingRate struct {
	gorm.Model
	Symbol      string    `gorm:"size:30;index;not null" json:"symbol"` // 合约交易对名称，例如 BTCUSDT。
	FundingRate float64   `gorm:"not null" json:"fundingRate"`          // 本周期资金费率，正数表示多方向空方支付，负数表示空方向多方支付。
	MarkPrice   float64   `gorm:"default:0" json:"markPrice"`           // 结算周期内使用的标记价格。
	IndexPrice  float64   `gorm:"default:0" json:"indexPrice"`          // 结算周期内使用的指数价格。
	SettleTime  time.Time `gorm:"index;not null" json:"settleTime"`     // 资金费率结算时间。
	Settled     bool      `gorm:"default:false" json:"settled"`         // 该资金费率周期是否已经完成结算。
}
