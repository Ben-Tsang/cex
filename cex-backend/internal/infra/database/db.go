package database

import (
	assetModel "cex_backend/internal/biz/asset/model"
	authModel "cex_backend/internal/biz/auth/model"
	notificationModel "cex_backend/internal/biz/notification/model"
	perpetualModel "cex_backend/internal/biz/perpetual/model"
	spotModel "cex_backend/internal/biz/spot/model"
	"cex_backend/internal/infra/logger"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// InitDB initializes PostgreSQL and migrates tables by business module.
func InitDB(dsn string) (*gorm.DB, error) {
	// 自定义 gorm 日志：保留慢 SQL 告警（>=200ms），但忽略 record not found——
	// 它是查无记录的正常情况（如查反向持仓判断是否平仓），不应刷成错误噪音。
	gormLog := gormlogger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  gormlogger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormLog})
	if err != nil {
		return nil, fmt.Errorf("connect database failed: %v", err)
	}

	fmt.Println("database migrating...")

	if err := migrateAuthTables(db); err != nil {
		return nil, err
	}
	if err := migrateAssetTables(db); err != nil {
		return nil, err
	}
	if err := migrateSpotTables(db); err != nil {
		return nil, err
	}
	if err := migrateNotificationTables(db); err != nil {
		return nil, err
	}
	if err := migratePerpetualTables(db); err != nil {
		return nil, err
	}

	if err = EnsureDefaultAdmin(db); err != nil {
		panic(err)
	}

	return db, nil
}

// migrateAuthTables migrates login users and role information.
func migrateAuthTables(db *gorm.DB) error {
	if err := db.AutoMigrate(&authModel.User{}); err != nil {
		return fmt.Errorf("migrate auth tables failed: %v", err)
	}
	logger.L.Info("auth tables migrated")
	return nil
}

// migrateAssetTables migrates coins, spot balances, and balance logs.
func migrateAssetTables(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&assetModel.Coin{},
		&assetModel.UserBalance{},
		&assetModel.UserBalanceLog{},
	); err != nil {
		return fmt.Errorf("migrate asset tables failed: %v", err)
	}
	logger.L.Info("asset tables migrated")
	return nil
}

// migrateSpotTables migrates spot pairs, orders, trades, and hot-query indexes.
func migrateSpotTables(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&spotModel.Pair{},
		&spotModel.Order{},
		&spotModel.Trade{},
	); err != nil {
		return fmt.Errorf("migrate spot tables failed: %v", err)
	}
	if err := migrateSpotIndexes(db); err != nil {
		return err
	}
	logger.L.Info("spot tables migrated")
	return nil
}

// migrateSpotIndexes adds indexes used by ticker, latest trades, and kline fallback queries.
func migrateSpotIndexes(db *gorm.DB) error {
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_trades_symbol_created_at_id_alive
		ON trades (symbol, created_at, id)
		WHERE deleted_at IS NULL
	`).Error; err != nil {
		return fmt.Errorf("migrate spot trade time index failed: %v", err)
	}

	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_trades_symbol_created_at_desc_alive
		ON trades (symbol, created_at DESC, id DESC)
		WHERE deleted_at IS NULL
	`).Error; err != nil {
		return fmt.Errorf("migrate spot trade latest index failed: %v", err)
	}

	return nil
}

// migrateNotificationTables migrates user notification center tables.
func migrateNotificationTables(db *gorm.DB) error {
	if err := db.AutoMigrate(&notificationModel.Notification{}); err != nil {
		return fmt.Errorf("migrate notification tables failed: %v", err)
	}
	// 未读消息数查询的热点索引，加速 CountUnread（user_id + read_status）。
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_notifications_user_unread_alive
		ON notifications (user_id, read_status)
		WHERE deleted_at IS NULL
	`).Error; err != nil {
		return fmt.Errorf("migrate notification unread index failed: %v", err)
	}
	logger.L.Info("notification tables migrated")
	return nil
}

// migratePerpetualTables migrates perpetual contracts, accounts, orders, trades, positions, flows, and funding rates.
func migratePerpetualTables(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&perpetualModel.PerpetualContract{},
		&perpetualModel.PerpetualAccount{},
		&perpetualModel.PerpetualOrder{},
		&perpetualModel.PerpetualTrade{},
		&perpetualModel.PerpetualPosition{},
		&perpetualModel.PerpetualBalanceFlow{},
		&perpetualModel.PerpetualFundingRate{},
		&perpetualModel.PerpetualTriggerOrder{},
		&perpetualModel.PerpetualInsuranceFund{},
		&perpetualModel.PerpetualInsuranceFundFlow{},
		&perpetualModel.PerpetualLiquidationEvent{},
	); err != nil {
		return fmt.Errorf("migrate perpetual tables failed: %v", err)
	}
	logger.L.Info("perpetual tables migrated")
	return nil
}
