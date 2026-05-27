package repo

import (
	"cex_backend/internal/biz/spot/model"

	"gorm.io/gorm"
)

type TradeRepo struct {
	db *gorm.DB
}

func NewTradeRepo(db *gorm.DB) *TradeRepo {
	return &TradeRepo{db: db}
}

func (r *TradeRepo) Create(tx *gorm.DB, trade *model.Trade) error {
	return tx.Create(trade).Error
}

func (r *TradeRepo) ListByOrderAndUser(orderID uint, userID uint64) ([]model.Trade, error) {
	var list []model.Trade
	err := r.db.
		Where("(buy_id = ? AND buyer_id = ?) OR (sell_id = ? AND seller_id = ?)", orderID, userID, orderID, userID).
		Order("id desc").
		Find(&list).Error
	return list, err
}
