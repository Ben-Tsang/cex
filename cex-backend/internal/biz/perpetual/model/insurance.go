package model

import "gorm.io/gorm"

// PerpetualInsuranceFundFlowType 表示永续合约保险基金流水类型。
type PerpetualInsuranceFundFlowType string

const (
	PerpetualFlowInsuranceCover PerpetualFlowType = "insurance_cover" // 保险基金亏损兜底流水。

	PerpetualInsuranceFundFlowIncome  PerpetualInsuranceFundFlowType = "income"  // 保险基金收入。
	PerpetualInsuranceFundFlowExpense PerpetualInsuranceFundFlowType = "expense" // 保险基金支出。
)

// PerpetualInsuranceFund 是永续合约保险基金余额表。
// 保险基金用于强平后账户亏损兜底，避免用户合约账户因为穿仓直接变成负数。
type PerpetualInsuranceFund struct {
	gorm.Model
	SettleCoin   string  `gorm:"size:20;uniqueIndex;not null;default:'USDT'" json:"settleCoin"` // 保险基金结算币种。
	Balance      float64 `gorm:"default:0" json:"balance"`                                      // 当前保险基金余额。
	TotalIncome  float64 `gorm:"default:0" json:"totalIncome"`                                  // 历史累计收入。
	TotalExpense float64 `gorm:"default:0" json:"totalExpense"`                                 // 历史累计支出。
}

// PerpetualInsuranceFundFlow 是永续合约保险基金流水表。
// 每次强平亏损兜底、后续平台注资或强平剩余划入，都应该形成一条可追踪流水。
type PerpetualInsuranceFundFlow struct {
	gorm.Model
	SettleCoin    string                         `gorm:"size:20;index;not null;default:'USDT'" json:"settleCoin"` // 流水结算币种。
	Symbol        string                         `gorm:"size:30;index;default:''" json:"symbol"`                  // 关联合约交易对。
	FlowType      PerpetualInsuranceFundFlowType `gorm:"size:20;index;not null" json:"flowType"`                  // 收入或支出。
	Amount        float64                        `gorm:"not null" json:"amount"`                                  // 本次变动金额，始终记录正数。
	BeforeBalance float64                        `gorm:"default:0" json:"beforeBalance"`                          // 变动前保险基金余额。
	AfterBalance  float64                        `gorm:"default:0" json:"afterBalance"`                           // 变动后保险基金余额。
	RefType       string                         `gorm:"size:30;default:''" json:"refType"`                       // 关联业务类型。
	RefID         uint                           `gorm:"default:0" json:"refId"`                                  // 关联业务记录 ID。
	Remark        string                         `gorm:"size:255;default:''" json:"remark"`                       // 流水备注。
}
