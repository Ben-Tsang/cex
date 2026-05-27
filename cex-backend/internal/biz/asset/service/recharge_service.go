package service

import (
	"cex_backend/internal/biz/asset/model"
	"cex_backend/internal/support/dto"
	"errors"

	"gorm.io/gorm"
)

type RechargeService struct {
	db *gorm.DB
}

func NewRechargeService(db *gorm.DB) *RechargeService {
	return &RechargeService{db: db}
}

// ManualRecharge 为当前用户执行测试充值，并写入现货账户资金流水。
func (s *RechargeService) ManualRecharge(uid uint64, symbol string, amount float64) error {
	_, err := s.ManualRechargeWithLog(uid, symbol, amount)
	return err
}

// ManualRechargeWithLog 为当前用户执行测试充值，并返回本次生成的充值流水。
func (s *RechargeService) ManualRechargeWithLog(uid uint64, symbol string, amount float64) (*model.UserBalanceLog, error) {
	if amount <= 0 {
		return nil, errors.New("金额必须大于 0")
	}
	if uid == 0 {
		return nil, errors.New("用户ID不能为空")
	}

	var rechargeLog model.UserBalanceLog
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var bal model.UserBalance
		err := tx.Where("user_id = ? AND symbol = ?", uid, symbol).First(&bal).Error

		// 【修复】只有真异常才返回，未找到不返回
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		// 未找到 → 创建
		if errors.Is(err, gorm.ErrRecordNotFound) {
			newBal := model.UserBalance{
				UserID:    uid,
				Symbol:    symbol,
				Available: amount,
				Coin:      symbol, // 加这行
				Frozen:    0,
				Status:    model.BalanceStatusNormal,
			}
			if err := tx.Create(&newBal).Error; err != nil {
				return err
			}
			bal = newBal
		} else {
			bal.Available += amount
			if err := tx.Save(&bal).Error; err != nil {
				return err
			}
		}

		// 写入流水
		rechargeLog = model.UserBalanceLog{
			UserID: uid,
			Symbol: symbol,
			Type:   model.BalanceLogRecharge,
			Amount: amount,
			Before: bal.Available - amount,
			After:  bal.Available,
			Remark: "后台手动充值",
		}
		return tx.Create(&rechargeLog).Error
	})
	if err != nil {
		return nil, err
	}
	return &rechargeLog, nil
}

// ListRechargeLogs 分页查询当前用户充值记录，可按币种和最小充值金额筛选。
func (s *RechargeService) ListRechargeLogs(uid uint64, symbol string, pageNo, pageSize int, minAmount float64) (*dto.PageResult[model.UserBalanceLog], error) {
	if uid == 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if pageNo <= 0 {
		pageNo = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	db := s.db.Where("user_id = ? AND type = ?", uid, model.BalanceLogRecharge)
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	if minAmount > 0 {
		db = db.Where("amount >= ?", minAmount)
	}
	var total int64
	if err := db.Model(&model.UserBalanceLog{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var list []model.UserBalanceLog
	err := db.Order("id DESC").Offset((pageNo - 1) * pageSize).Limit(pageSize).Find(&list).Error
	if err != nil {
		return nil, err
	}
	return &dto.PageResult[model.UserBalanceLog]{
		Records: list,
		Total:   int(total),
		Current: pageNo,
		Size:    pageSize,
		Pages:   (int(total) + pageSize - 1) / pageSize,
	}, nil
}
