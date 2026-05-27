package repo

import (
	"cex_backend/internal/biz/perpetual/model"
	"time"

	"gorm.io/gorm"
)

// PerpetualTradeRepo 负责永续合约成交表的数据访问。
// 该表记录撮合产生的每一笔合约成交明细。
type PerpetualTradeRepo struct {
	db *gorm.DB
}

// LatestPrice 查询指定永续合约最近一笔成交价。
// 该价格用于计算合约市场相对指数价的溢价，不直接作为强平风控价。
func (r *PerpetualTradeRepo) LatestPrice(symbol string) (float64, error) {
	var trade model.PerpetualTrade
	err := r.db.
		Select("price").
		Where("symbol = ?", symbol).
		Order("created_at DESC, id DESC").
		First(&trade).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	return trade.Price, nil
}

// NewPerpetualTradeRepo 创建永续合约成交仓库。
func NewPerpetualTradeRepo(db *gorm.DB) *PerpetualTradeRepo {
	return &PerpetualTradeRepo{db: db}
}

// CreateTx 在事务中新增成交记录。
// 成交记录通常需要和订单成交量、持仓、账户资金同步提交。
func (r *PerpetualTradeRepo) CreateTx(tx *gorm.DB, trade *model.PerpetualTrade) error {
	return tx.Create(trade).Error
}

// ListByUser 查询用户成交记录，可按交易对过滤并限制返回数量。
func (r *PerpetualTradeRepo) ListByUser(userID uint64, symbol string, limit int) ([]model.PerpetualTrade, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	db := r.db.Where("buyer_id = ? OR seller_id = ?", userID, userID)
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.PerpetualTrade
	err := db.Order("id desc").Limit(limit).Find(&list).Error
	return list, err
}

// ListRecentBySymbol 查询指定永续合约的公开最新成交记录。
// 该方法用于行情面板的“最新成交”，不按用户过滤，数据来源是 perpetual_trades 表。
func (r *PerpetualTradeRepo) ListRecentBySymbol(symbol string, limit int) ([]model.PerpetualTrade, error) {
	if limit <= 0 || limit > 200 {
		limit = 24
	}
	db := r.db
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.PerpetualTrade
	err := db.Order("id desc").Limit(limit).Find(&list).Error
	return list, err
}

// ListBySymbolTimeRange 查询指定时间范围内的永续合约成交。
// 该方法用于从 perpetual_trades 聚合生成永续合约 K 线。
func (r *PerpetualTradeRepo) ListBySymbolTimeRange(symbol string, start, end time.Time) ([]model.PerpetualTrade, error) {
	var list []model.PerpetualTrade
	err := r.db.
		Where("symbol = ? AND created_at >= ? AND created_at <= ?", symbol, start, end).
		Order("created_at ASC, id ASC").
		Find(&list).Error
	return list, err
}

// ListRecentForKline 查询最近一批成交，用于在最近时间窗口没有成交时兜底生成历史 K 线。
func (r *PerpetualTradeRepo) ListRecentForKline(symbol string, limit int) ([]model.PerpetualTrade, error) {
	if limit <= 0 || limit > 50000 {
		limit = 50000
	}
	var list []model.PerpetualTrade
	err := r.db.
		Where("symbol = ?", symbol).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, nil
}
