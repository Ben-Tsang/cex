package repo

import (
	"cex_backend/internal/biz/perpetual/model"
	"errors"

	"gorm.io/gorm"
)

// PerpetualPositionRepo 负责永续合约持仓表的数据访问。
// 该表记录用户在某个合约方向上的当前仓位、开仓均价、保证金、未实现盈亏和强平价。
type PerpetualPositionRepo struct {
	db *gorm.DB
}

// NewPerpetualPositionRepo 创建永续合约持仓仓库。
func NewPerpetualPositionRepo(db *gorm.DB) *PerpetualPositionRepo {
	return &PerpetualPositionRepo{db: db}
}

// DB 返回当前仓库使用的数据库连接，供需要事务组合的业务服务使用。
func (r *PerpetualPositionRepo) DB() *gorm.DB {
	return r.db
}

// ListActiveBySymbol 查询指定合约当前所有有效持仓。
// 标记价格变化时会批量重算这些持仓的未实现盈亏、强平距离和风险数据。
func (r *PerpetualPositionRepo) ListActiveBySymbol(symbol string) ([]model.PerpetualPosition, error) {
	var list []model.PerpetualPosition
	err := r.db.
		Where("symbol = ? AND amount > ?", symbol, 0).
		Order("id asc").
		Find(&list).Error
	return list, err
}

// ListActive 查询当前所有有效持仓。
func (r *PerpetualPositionRepo) ListActive(limit int) ([]model.PerpetualPosition, error) {
	if limit <= 0 || limit > 500 {
		limit = 500
	}
	var list []model.PerpetualPosition
	err := r.db.
		Where("amount > ?", 0).
		Order("id desc").
		Limit(limit).
		Find(&list).Error
	return list, err
}

// Save 保存持仓变化。
// 该方法用于非交易结算场景，例如标记价格变化时刷新持仓风控快照。
func (r *PerpetualPositionRepo) Save(position *model.PerpetualPosition) error {
	return r.db.Save(position).Error
}

// ListByUser 查询用户持仓列表，可按交易对过滤。
func (r *PerpetualPositionRepo) ListByUser(userID uint64, symbol string) ([]model.PerpetualPosition, error) {
	db := r.db.Where("user_id = ? AND amount > ?", userID, 0)
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.PerpetualPosition
	err := db.Order("id desc").Find(&list).Error
	return list, err
}

// GetOne 查询用户在指定交易对和方向上的单个持仓。
func (r *PerpetualPositionRepo) GetOne(userID uint64, symbol string, side model.PerpetualPositionSide) (*model.PerpetualPosition, error) {
	var position model.PerpetualPosition
	err := r.db.Where("user_id = ? AND symbol = ? AND position_side = ?", userID, symbol, side).First(&position).Error
	return &position, err
}

// GetOneTx 在事务中查询用户指定交易对和方向的持仓。
// 市价成交、平仓和强平都需要在同一事务内读取并更新持仓，避免并发下仓位数量不一致。
func (r *PerpetualPositionRepo) GetOneTx(tx *gorm.DB, userID uint64, symbol string, side model.PerpetualPositionSide) (*model.PerpetualPosition, error) {
	var position model.PerpetualPosition
	err := tx.Where("user_id = ? AND symbol = ? AND position_side = ?", userID, symbol, side).First(&position).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &position, err
}

// SaveTx 在事务中保存持仓变化。
// 撮合成交、平仓、强平和资金费结算都需要与账户资金变化保持同一事务。
func (r *PerpetualPositionRepo) SaveTx(tx *gorm.DB, position *model.PerpetualPosition) error {
	return tx.Save(position).Error
}

// DeleteTx 在事务中物理删除持仓记录。
// 仓位被全部平掉后应删除该记录（主流做法），保持持仓表干净。
// 必须用 Unscoped 硬删除：持仓表在 (user_id, symbol, position_side) 上有唯一索引，
// 软删除会保留物理行，导致同方向再次开仓时插入冲突。
func (r *PerpetualPositionRepo) DeleteTx(tx *gorm.DB, position *model.PerpetualPosition) error {
	if position == nil || position.ID == 0 {
		return nil
	}
	return tx.Unscoped().Delete(position).Error
}
