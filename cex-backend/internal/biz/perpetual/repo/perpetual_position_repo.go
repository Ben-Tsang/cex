package repo

import (
	"cex_backend/internal/biz/perpetual/model"
	"errors"

	"gorm.io/gorm"
)

// PerpetualPositionRepo 璐熻矗姘哥画鍚堢害鎸佷粨琛ㄧ殑鏁版嵁璁块棶銆?// 璇ヨ〃璁板綍鐢ㄦ埛鍦ㄦ煇涓悎绾︽柟鍚戜笂鐨勫綋鍓嶄粨浣嶃€佸紑浠撳潎浠枫€佷繚璇侀噾銆佹湭瀹炵幇鐩堜簭鍜屽己骞充环銆?
type PerpetualPositionRepo struct {
	db *gorm.DB
}

// NewPerpetualPositionRepo 鍒涘缓姘哥画鍚堢害鎸佷粨浠撳簱銆?
func NewPerpetualPositionRepo(db *gorm.DB) *PerpetualPositionRepo {
	return &PerpetualPositionRepo{db: db}
}

// DB 杩斿洖褰撳墠浠撳簱浣跨敤鐨勬暟鎹簱杩炴帴锛屼緵闇€瑕佷簨鍔＄粍鍚堢殑涓氬姟鏈嶅姟浣跨敤銆?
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

// ListByUser 鏌ヨ鐢ㄦ埛鎸佷粨鍒楄〃锛屽彲鎸変氦鏄撳杩囨护銆?
func (r *PerpetualPositionRepo) ListByUser(userID uint64, symbol string) ([]model.PerpetualPosition, error) {
	db := r.db.Where("user_id = ? AND amount > ?", userID, 0)
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.PerpetualPosition
	err := db.Order("id desc").Find(&list).Error
	return list, err
}

// GetOne 鏌ヨ鐢ㄦ埛鍦ㄦ寚瀹氫氦鏄撳鍜屾柟鍚戜笂鐨勫崟涓寔浠撱€?
func (r *PerpetualPositionRepo) GetOne(userID uint64, symbol string, side model.PerpetualPositionSide) (*model.PerpetualPosition, error) {
	var position model.PerpetualPosition
	err := r.db.Where("user_id = ? AND symbol = ? AND position_side = ?", userID, symbol, side).First(&position).Error
	return &position, err
}

// GetOneTx 鍦ㄤ簨鍔′腑鏌ヨ鐢ㄦ埛鎸囧畾浜ゆ槗瀵瑰拰鏂瑰悜鐨勬寔浠撱€?// 甯備环鎴愪氦銆佸钩浠撳拰寮哄钩閮介渶瑕佸湪鍚屼竴浜嬪姟鍐呰鍙栧苟鏇存柊鎸佷粨锛岄伩鍏嶅苟鍙戜笅浠撲綅鏁伴噺涓嶄竴鑷淬€?
func (r *PerpetualPositionRepo) GetOneTx(tx *gorm.DB, userID uint64, symbol string, side model.PerpetualPositionSide) (*model.PerpetualPosition, error) {
	var position model.PerpetualPosition
	err := tx.Where("user_id = ? AND symbol = ? AND position_side = ?", userID, symbol, side).First(&position).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &position, err
}

// SaveTx 鍦ㄤ簨鍔′腑淇濆瓨鎸佷粨鍙樺寲銆?// 鎾悎鎴愪氦銆佸钩浠撱€佸己骞冲拰璧勯噾璐圭粨绠楅兘闇€瑕佷笌璐︽埛璧勯噾鍙樺寲淇濇寔鍚屼竴浜嬪姟銆?
func (r *PerpetualPositionRepo) SaveTx(tx *gorm.DB, position *model.PerpetualPosition) error {
	return tx.Save(position).Error
}
