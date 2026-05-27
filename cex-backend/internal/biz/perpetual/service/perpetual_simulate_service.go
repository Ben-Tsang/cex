package service

import (
	authModel "cex_backend/internal/biz/auth/model"
	authRepo "cex_backend/internal/biz/auth/repo"
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	perpetualEngine "cex_backend/internal/engine/core/perpetual"
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"

	"gorm.io/gorm"
)

var perpetualSimUserIDs = []uint64{2001, 2002, 2003, 2004, 2005}

const (
	perpetualSimDefaultSymbol = "BTCUSDT"
	perpetualSimBasePrice     = 50000.0
	perpetualSimMinAmount     = 0.001
	perpetualSimMaxAmount     = 0.02
	perpetualSimTakerRate     = 80
	perpetualSimMargin        = 2000000.0
)

// PerpetualSimulateService creates random perpetual orders for local market testing.
type PerpetualSimulateService struct {
	userRepo     *authRepo.UserRepo
	accountRepo  *repo.PerpetualAccountRepo
	contractRepo *repo.PerpetualContractRepo
	orderSvc     *PerpetualOrderService
	lastPrice    float64
}

// NewPerpetualSimulateService builds the perpetual simulator with account and order dependencies.
func NewPerpetualSimulateService(
	userRepo *authRepo.UserRepo,
	accountRepo *repo.PerpetualAccountRepo,
	contractRepo *repo.PerpetualContractRepo,
	orderSvc *PerpetualOrderService,
) *PerpetualSimulateService {
	return &PerpetualSimulateService{
		userRepo:     userRepo,
		accountRepo:  accountRepo,
		contractRepo: contractRepo,
		orderSvc:     orderSvc,
		lastPrice:    perpetualSimBasePrice,
	}
}

// Start launches the background perpetual random order loop.
func (s *PerpetualSimulateService) Start() {
	go func() {
		fmt.Println("[PERP-SIMULATE] smart mode started | one order every 1~2s | isolated perpetual book")
		os.Stdout.Sync()

		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("[PERP-SIMULATE] recovered: %v\n", err)
				os.Stdout.Sync()
			}
		}()

		rand.Seed(time.Now().UnixNano())
		s.ensureUsersAndMargins()
		s.autoOrderLoop()
	}()
}

// ensureUsersAndMargins makes sure simulator users have enough perpetual margin.
func (s *PerpetualSimulateService) ensureUsersAndMargins() {
	db := s.accountRepo.DB()
	for _, uid := range perpetualSimUserIDs {
		user, _ := s.userRepo.GetByID(uid)
		if user == nil {
			user = &authModel.User{
				ID:         uid,
				Username:   fmt.Sprintf("perp_sim_%d", uid),
				Password:   "$2a$10$eJZHKRbp7LddcU5eVlbXUuKcwv4vGdU1xKpQpQpQpQ",
				Role:       1,
				Status:     1,
				InviteCode: fmt.Sprintf("PSIM%v", uid),
				ParentID:   0,
			}
			_ = s.userRepo.CreateUser(user)
		}

		err := db.Transaction(func(tx *gorm.DB) error {
			account, err := s.accountRepo.GetOrCreateTx(tx, uid, "USDT")
			if err != nil {
				return err
			}
			if account.AvailableMargin >= 50000 {
				return nil
			}
			_, err = s.accountRepo.AddAvailableMarginTx(tx, uid, "USDT", perpetualSimMargin)
			return err
		})
		if err != nil {
			fmt.Printf("[PERP-SIMULATE] margin prepare fail | user=%d | err=%s\n", uid, err.Error())
		}
	}

	fmt.Println("[PERP-SIMULATE] users and margins ready")
	os.Stdout.Sync()
}

// autoOrderLoop continuously generates smart maker/taker orders.
func (s *PerpetualSimulateService) autoOrderLoop() {
	for {
		time.Sleep(time.Duration(1+rand.Intn(2)) * time.Second)
		s.walkPrice()
		s.placeSmartOrder()
	}
}

// placeSmartOrder submits one random perpetual order.
func (s *PerpetualSimulateService) placeSmartOrder() {
	contract := s.pickContract()
	if contract == nil {
		return
	}
	uid := perpetualSimUserIDs[rand.Intn(len(perpetualSimUserIDs))]
	side, positionSide, price, mode := s.genSmartOrderPrice(contract.Symbol)
	amount := s.genAmount(contract)
	req := PerpetualCreateOrderRequest{
		Symbol:       contract.Symbol,
		Side:         side,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: positionSide,
		MarginMode:   model.PerpetualMarginModeIsolated,
		ReduceOnly:   false,
		Price:        price,
		Amount:       amount,
		Leverage:     1 + rand.Intn(minInt(contract.MaxLeverage, 20)),
	}

	order, err := s.orderSvc.CreateOrder(uid, req, s.lastPrice)
	if err != nil {
		fmt.Printf("[PERP-SIMULATE] fail | %s | user=%d | %-4s | price=%.2f | amount=%.6f | err=%s\n",
			mode, uid, side, price, amount, err.Error())
	} else {
		fmt.Printf("[PERP-SIMULATE] ok   | %s | user=%d | %-4s | price=%.2f | amount=%.6f | status=%d\n",
			mode, uid, side, price, amount, order.Status)
	}
	os.Stdout.Sync()
}

// pickContract selects the first enabled perpetual contract, falling back to BTCUSDT.
func (s *PerpetualSimulateService) pickContract() *model.PerpetualContract {
	list, err := s.contractRepo.ListEnabled()
	if err == nil && len(list) > 0 {
		return &list[rand.Intn(len(list))]
	}
	contract, err := s.contractRepo.GetBySymbol(perpetualSimDefaultSymbol)
	if err != nil {
		return nil
	}
	return contract
}

// genSmartOrderPrice chooses a maker or taker price from the perpetual order book.
func (s *PerpetualSimulateService) genSmartOrderPrice(symbol string) (model.PerpetualOrderSide, model.PerpetualPositionSide, float64, string) {
	ob := perpetualEngine.GetOrderBook(symbol)
	bestBid := ob.GetBestBuy()
	bestAsk := ob.GetBestSell()

	switch {
	case bestBid != nil && bestAsk != nil:
		s.lastPrice = roundPerpetualPrice((bestBid.Price + bestAsk.Price) / 2)
		if rand.Intn(100) < perpetualSimTakerRate {
			if rand.Intn(2) == 0 {
				return model.PerpetualOrderSideBuy, model.PerpetualPositionSideLong, roundPerpetualPrice(bestAsk.Price + rand.Float64()*1.5), "SMART-TAKER"
			}
			return model.PerpetualOrderSideSell, model.PerpetualPositionSideShort, roundPerpetualPrice(bestBid.Price - rand.Float64()*1.5), "SMART-TAKER"
		}
		spread := math.Max(bestAsk.Price-bestBid.Price, 0.02)
		if rand.Intn(2) == 0 {
			price := roundPerpetualPrice(bestAsk.Price - minFloat64(0.5, spread/2))
			if price <= bestBid.Price {
				price = roundPerpetualPrice(bestBid.Price + 0.01)
			}
			return model.PerpetualOrderSideSell, model.PerpetualPositionSideShort, price, "SMART-MAKER"
		}
		price := roundPerpetualPrice(bestBid.Price + minFloat64(0.5, spread/2))
		if price >= bestAsk.Price {
			price = roundPerpetualPrice(bestAsk.Price - 0.01)
		}
		return model.PerpetualOrderSideBuy, model.PerpetualPositionSideLong, price, "SMART-MAKER"
	case bestAsk != nil:
		return model.PerpetualOrderSideBuy, model.PerpetualPositionSideLong, roundPerpetualPrice(bestAsk.Price + rand.Float64()*2), "SMART-TAKER"
	case bestBid != nil:
		return model.PerpetualOrderSideSell, model.PerpetualPositionSideShort, roundPerpetualPrice(bestBid.Price - rand.Float64()*2), "SMART-TAKER"
	default:
		return s.genBootstrapMakerOrder()
	}
}

// genBootstrapMakerOrder creates the first two-sided book around the current simulated price.
func (s *PerpetualSimulateService) genBootstrapMakerOrder() (model.PerpetualOrderSide, model.PerpetualPositionSide, float64, string) {
	if rand.Intn(2) == 0 {
		price := s.lastPrice - 3 - rand.Float64()*10
		return model.PerpetualOrderSideBuy, model.PerpetualPositionSideLong, roundPerpetualPrice(price), "BOOTSTRAP"
	}
	price := s.lastPrice + 3 + rand.Float64()*10
	return model.PerpetualOrderSideSell, model.PerpetualPositionSideShort, roundPerpetualPrice(price), "BOOTSTRAP"
}

// walkPrice keeps the simulated mark price in a reasonable BTC range.
func (s *PerpetualSimulateService) walkPrice() {
	s.lastPrice += (rand.Float64() - 0.5) * 20
	if s.lastPrice < perpetualSimBasePrice*0.98 {
		s.lastPrice = perpetualSimBasePrice * 0.98
	}
	if s.lastPrice > perpetualSimBasePrice*1.02 {
		s.lastPrice = perpetualSimBasePrice * 1.02
	}
	s.lastPrice = roundPerpetualPrice(s.lastPrice)
}

// genAmount creates a valid simulated order amount based on contract precision.
func (s *PerpetualSimulateService) genAmount(contract *model.PerpetualContract) float64 {
	minAmount := math.Max(contract.MinAmount, perpetualSimMinAmount)
	amount := minAmount + rand.Float64()*(perpetualSimMaxAmount-minAmount)
	if rand.Intn(100) < 12 {
		amount = 0.02 + rand.Float64()*0.08
	}
	return roundPerpetualAmount(amount, contract.AmountPrecision)
}

func roundPerpetualPrice(v float64) float64 {
	return math.Round(v*100) / 100
}

func roundPerpetualAmount(v float64, precision int) float64 {
	if precision <= 0 {
		precision = 4
	}
	factor := math.Pow10(precision)
	return math.Round(v*factor) / factor
}

func minFloat64(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a <= 0 {
		return b
	}
	if a < b {
		return a
	}
	return b
}
