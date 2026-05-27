package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"time"
)

// PerpetualLiquidationEventService 负责永续合约强平事件业务。
type PerpetualLiquidationEventService struct {
	repo *repo.PerpetualLiquidationEventRepo
}

// NewPerpetualLiquidationEventService 创建永续合约强平事件服务。
func NewPerpetualLiquidationEventService(repo *repo.PerpetualLiquidationEventRepo) *PerpetualLiquidationEventService {
	return &PerpetualLiquidationEventService{repo: repo}
}

// Create 创建一条强平事件。
func (s *PerpetualLiquidationEventService) Create(event *model.PerpetualLiquidationEvent) error {
	return s.repo.Create(event)
}

// ListRecent 查询最近强平事件。
func (s *PerpetualLiquidationEventService) ListRecent(limit int) ([]model.PerpetualLiquidationEvent, error) {
	return s.repo.ListRecent(limit)
}

// CountSince 统计指定时间之后的强平事件数量。
func (s *PerpetualLiquidationEventService) CountSince(start time.Time) (int64, error) {
	return s.repo.CountSince(start)
}
