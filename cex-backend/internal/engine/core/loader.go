package core

import (
	"cex_backend/internal/engine/core/spot"

	"gorm.io/gorm"
)

func LoadOpenOrdersToOrderBook(db *gorm.DB) {
	spot.LoadOpenOrdersToOrderBook(db)
}
