package service

import (
	assetService "cex_backend/internal/biz/asset/service"
	authModel "cex_backend/internal/biz/auth/model"
	authRepo "cex_backend/internal/biz/auth/repo"
	"cex_backend/internal/biz/spot/model"
	"cex_backend/internal/engine/core"
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"
)

var testUserIDs = []uint64{1001, 1002, 1003, 1004, 1005}

// isSpotSimUser 判断是否为现货模拟账户。
// 模拟 bot 不需要站内通知：高频成交会把 notifications 表撑大、拖慢未读数查询。
func isSpotSimUser(uid uint64) bool {
	for _, id := range testUserIDs {
		if id == uid {
			return true
		}
	}
	return false
}

const (
	symbol    = "BTCUSDT"
	baseCoin  = "BTC"
	quoteCoin = "USDT"
	basePrice = 50000.0

	minAmount = 0.001
	maxAmount = 0.01

	takerRate = 80
)

type SimulateService struct {
	userRepo    *authRepo.UserRepo
	balanceSvc  *assetService.UserBalanceService
	rechargeSvc *assetService.RechargeService
	orderSvc    *OrderService
	lastPrice   float64
}

func NewSimulateService(
	userRepo *authRepo.UserRepo,
	balanceSvc *assetService.UserBalanceService,
	rechargeSvc *assetService.RechargeService,
	orderSvc *OrderService,
) *SimulateService {
	return &SimulateService{
		userRepo:    userRepo,
		balanceSvc:  balanceSvc,
		rechargeSvc: rechargeSvc,
		orderSvc:    orderSvc,
		lastPrice:   basePrice,
	}
}

func (s *SimulateService) Start() {
	go func() {
		fmt.Println("[SIMULATE] smart mode started | one order every 1~2s | book-aware pricing for higher match rate")
		os.Stdout.Sync()

		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("[SIMULATE] recovered: %v\n", err)
				os.Stdout.Sync()
			}
		}()

		rand.Seed(time.Now().UnixNano())
		s.ensureUsersAndBalances()
		s.autoOrderLoop()
	}()
}

func (s *SimulateService) ensureUsersAndBalances() {
	for _, uid := range testUserIDs {
		user, _ := s.userRepo.GetByID(uid)
		if user == nil {
			user = &authModel.User{
				ID:         uid,
				Username:   fmt.Sprintf("sim_%d", uid),
				Password:   "$2a$10$eJZHKRbp7LddcU5eVlbXUuKcwv4vGdU1xKpQpQpQpQ",
				Role:       1,
				Status:     1,
				InviteCode: fmt.Sprintf("SIM%v", uid),
				ParentID:   0,
			}
			_ = s.userRepo.CreateUser(user)
		}

		usdt, _ := s.balanceSvc.GetUserBalance(uid, quoteCoin)
		if usdt == nil || usdt.Available < 50000 {
			_ = s.rechargeSvc.ManualRecharge(uid, quoteCoin, 2000000)
		}

		btc, _ := s.balanceSvc.GetUserBalance(uid, baseCoin)
		if btc == nil || btc.Available < 10 {
			_ = s.rechargeSvc.ManualRecharge(uid, baseCoin, 100)
		}
	}

	fmt.Println("[SIMULATE] users and balances ready")
	os.Stdout.Sync()
}

func (s *SimulateService) autoOrderLoop() {
	for {
		time.Sleep(time.Duration(1+rand.Intn(2)) * time.Second)
		s.walkPrice()
		s.placeSmartOrder()
	}
}

func (s *SimulateService) placeSmartOrder() {
	uid := testUserIDs[rand.Intn(len(testUserIDs))]
	side, price, mode := s.genSmartOrderPrice()
	amount := s.genAmount()
	s.submitSimOrder(mode, uid, side, price, amount)
}

func (s *SimulateService) genSmartOrderPrice() (model.OrderSide, float64, string) {
	ob := core.GetOrderBook(symbol)
	bestBuy := ob.GetBestBuy()
	bestSell := ob.GetBestSell()

	switch {
	case bestBuy != nil && bestSell != nil:
		return s.genFromTwoSidedBook(bestBuy.Price, bestSell.Price)
	case bestSell != nil:
		// 只有卖盘时，优先出主动买单吃掉对手盘。
		price := roundPrice(bestSell.Price + rand.Float64()*2)
		return model.OrderSideBuy, price, "SMART-TAKER"
	case bestBuy != nil:
		// 只有买盘时，优先出主动卖单吃掉对手盘。
		price := roundPrice(bestBuy.Price - rand.Float64()*2)
		return model.OrderSideSell, price, "SMART-TAKER"
	default:
		return s.genBootstrapMakerOrder()
	}
}

func (s *SimulateService) genFromTwoSidedBook(bestBid, bestAsk float64) (model.OrderSide, float64, string) {
	if bestAsk > 0 && bestBid > 0 {
		s.lastPrice = roundPrice((bestBid + bestAsk) / 2)
	}

	// 大部分时间主动跨价，提高单笔订单撮合率。
	if rand.Intn(100) < takerRate {
		if rand.Intn(2) == 0 {
			price := roundPrice(bestAsk + rand.Float64()*1.5)
			return model.OrderSideBuy, price, "SMART-TAKER"
		}

		price := roundPrice(bestBid - rand.Float64()*1.5)
		return model.OrderSideSell, price, "SMART-TAKER"
	}

	// 少量时间补盘口，但尽量贴近对手盘，为下一笔成交创造条件。
	spread := bestAsk - bestBid
	if spread < 0.02 {
		spread = 0.02
	}

	if rand.Intn(2) == 0 {
		price := roundPrice(bestAsk - minFloat(0.5, spread/2))
		if price <= bestBid {
			price = roundPrice(bestBid + 0.01)
		}
		return model.OrderSideSell, price, "SMART-MAKER"
	}

	price := roundPrice(bestBid + minFloat(0.5, spread/2))
	if price >= bestAsk {
		price = roundPrice(bestAsk - 0.01)
	}
	return model.OrderSideBuy, price, "SMART-MAKER"
}

func (s *SimulateService) genBootstrapMakerOrder() (model.OrderSide, float64, string) {
	if rand.Intn(2) == 0 {
		price := s.lastPrice - 3 - rand.Float64()*10
		return model.OrderSideBuy, roundPrice(price), "BOOTSTRAP"
	}

	price := s.lastPrice + 3 + rand.Float64()*10
	return model.OrderSideSell, roundPrice(price), "BOOTSTRAP"
}

func (s *SimulateService) submitSimOrder(mode string, uid uint64, side model.OrderSide, price, amount float64) {
	orderNo := fmt.Sprintf("SIM%d%d", time.Now().UnixNano(), rand.Intn(999999))
	order := &model.Order{
		OrderNo:    orderNo,
		UserID:     uid,
		Symbol:     symbol,
		Side:       side,
		Type:       model.OrderTypeLimit,
		Price:      price,
		Amount:     amount,
		Total:      price * amount,
		DealAmount: 0,
		DealTotal:  0,
	}

	err := s.orderSvc.Create(order)
	if err != nil {
		fmt.Printf("[SIMULATE] fail | %s | user=%d | %-4s | price=%.2f | amount=%.6f | err=%s\n",
			mode, uid, side, price, amount, err.Error())
	} else {
		fmt.Printf("[SIMULATE] ok   | %s | user=%d | %-4s | price=%.2f | amount=%.6f\n",
			mode, uid, side, price, amount)
	}
	os.Stdout.Sync()
}

func (s *SimulateService) walkPrice() {
	change := (rand.Float64() - 0.5) * 20
	s.lastPrice += change

	if s.lastPrice < basePrice*0.98 {
		s.lastPrice = basePrice * 0.98
	}
	if s.lastPrice > basePrice*1.02 {
		s.lastPrice = basePrice * 1.02
	}

	s.lastPrice = roundPrice(s.lastPrice)
}

func (s *SimulateService) genAmount() float64 {
	amount := minAmount + rand.Float64()*(maxAmount-minAmount)
	if rand.Intn(100) < 15 {
		amount = 0.01 + rand.Float64()*0.05
	}
	return roundAmount(amount)
}

func roundPrice(v float64) float64 {
	return math.Round(v*100) / 100
}

func roundAmount(v float64) float64 {
	return math.Round(v*1000000) / 1000000
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
