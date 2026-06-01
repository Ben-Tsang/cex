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
	"sync"
	"time"

	"gorm.io/gorm"
)

// perpetualSimUserIDs 是吃单/随机流账户。
var perpetualSimUserIDs = []uint64{2001, 2002, 2003, 2004, 2005}

// 做市挂单专用账户：买侧只挂买单（持多）、卖侧只挂卖单（持空），与吃单账户隔离，
// 避免单向持仓模式下挂单被转换成 reduce-only。它们负责在盘口两侧持续维持挂单，
// 保证用户的开仓/平仓市价单始终有对手盘可成交（真实交易所靠做市商提供的流动性）。
var (
	perpetualSimMakerBidUserIDs = []uint64{2006, 2007}
	perpetualSimMakerAskUserIDs = []uint64{2008, 2009}
)

const (
	perpetualSimDefaultSymbol = "BTCUSDT"
	perpetualSimBasePrice     = 50000.0
	perpetualSimMinAmount     = 0.001
	perpetualSimMaxAmount     = 0.02
	perpetualSimTakerRate     = 80
	perpetualSimMargin        = 2000000.0

	// perpetualSimMaxPosition 单账户单合约的最大基础币持仓，超过则强制反向平仓，
	// 防止吃单账户持仓单边累积、最终耗尽保证金。
	perpetualSimMaxPosition = 0.5

	perpetualSimDepthLevels   = 8               // 做市每侧维持的盘口档数
	perpetualSimDepthRefresh  = 2 * time.Second // 做市补单周期
	perpetualSimMakerLeverage = 5               // 做市挂单使用的杠杆
)

// allPerpetualSimUserIDs 返回全部模拟账户（吃单 + 做市），用于统一开户与注资。
func allPerpetualSimUserIDs() []uint64 {
	ids := make([]uint64, 0, len(perpetualSimUserIDs)+len(perpetualSimMakerBidUserIDs)+len(perpetualSimMakerAskUserIDs))
	ids = append(ids, perpetualSimUserIDs...)
	ids = append(ids, perpetualSimMakerBidUserIDs...)
	ids = append(ids, perpetualSimMakerAskUserIDs...)
	return ids
}

// isPerpetualSimUser 判断是否为永续模拟账户（吃单或做市）。
// 模拟 bot 不需要站内通知：高频成交会把 notifications 表撑大、拖慢未读数查询。
func isPerpetualSimUser(uid uint64) bool {
	for _, id := range allPerpetualSimUserIDs() {
		if id == uid {
			return true
		}
	}
	return false
}

// PerpetualSimulateService 永续合约本地行情模拟器。
// 设计对齐现货模拟：随机下单、但始终参考当前订单簿定价（大概率主动跨价吃单），
// 目标是尽量多地撮合成交，从而持续驱动 K 线、最新成交与盘口推送。
// 与现货的唯一区别是：现货固定打单一符号，这里对每个启用合约分别维护价格并独立下单，
// 保证每个合约都有和现货同等的成交密度，而不是把订单流稀释到随机某一个合约上。
type PerpetualSimulateService struct {
	userRepo     *authRepo.UserRepo
	accountRepo  *repo.PerpetualAccountRepo
	contractRepo *repo.PerpetualContractRepo
	positionRepo *repo.PerpetualPositionRepo
	orderSvc     *PerpetualOrderService
	priceMu      sync.RWMutex
	lastPrices   map[string]float64 // 按合约维护的模拟参考价，盘口维护和随机下单会并发访问。
}

// NewPerpetualSimulateService builds the perpetual simulator with account and order dependencies.
func NewPerpetualSimulateService(
	userRepo *authRepo.UserRepo,
	accountRepo *repo.PerpetualAccountRepo,
	contractRepo *repo.PerpetualContractRepo,
	positionRepo *repo.PerpetualPositionRepo,
	orderSvc *PerpetualOrderService,
) *PerpetualSimulateService {
	return &PerpetualSimulateService{
		userRepo:     userRepo,
		accountRepo:  accountRepo,
		contractRepo: contractRepo,
		positionRepo: positionRepo,
		orderSvc:     orderSvc,
		lastPrices:   make(map[string]float64),
	}
}

// Start launches the background perpetual random order loop.
func (s *PerpetualSimulateService) Start() {
	go func() {
		fmt.Println("[PERP-SIMULATE] smart mode started | book-aware pricing per contract | maximize match rate")
		os.Stdout.Sync()

		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("[PERP-SIMULATE] recovered: %v\n", err)
				os.Stdout.Sync()
			}
		}()

		rand.Seed(time.Now().UnixNano())
		s.ensureUsersAndMargins()
		go s.maintainDepthLoop() // 做市账户持续维持盘口流动性，保证用户开/平仓可成交
		s.autoOrderLoop()        // 吃单/随机流，驱动成交与行情
	}()
}

// ensureUsersAndMargins makes sure simulator users have enough perpetual margin.
func (s *PerpetualSimulateService) ensureUsersAndMargins() {
	db := s.accountRepo.DB()
	for _, uid := range allPerpetualSimUserIDs() {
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

// autoOrderLoop 每个周期对所有启用合约各下一单，使每个合约都保持与现货同等的成交密度。
func (s *PerpetualSimulateService) autoOrderLoop() {
	for {
		time.Sleep(time.Duration(1+rand.Intn(2)) * time.Second)
		contracts := s.enabledContracts()
		for i := range contracts {
			contract := &contracts[i]
			s.walkPrice(contract.Symbol)
			s.placeSmartOrder(contract)
		}
	}
}

// maintainDepthLoop 周期性为每个启用合约维持盘口阶梯，保证盘口两侧始终有挂单。
// 这是用户开/平仓市价单能够成交的前提：撮合需要真实的对手盘流动性。
func (s *PerpetualSimulateService) maintainDepthLoop() {
	for {
		time.Sleep(perpetualSimDepthRefresh)
		contracts := s.enabledContracts()
		for i := range contracts {
			s.maintainContractDepth(&contracts[i])
		}
	}
}

// maintainContractDepth 检查单个合约盘口，缺档时由做市账户在不交叉的价位补齐买卖两侧。
func (s *PerpetualSimulateService) maintainContractDepth(contract *model.PerpetualContract) {
	if contract == nil || contract.Symbol == "" {
		return
	}
	ob := perpetualEngine.GetOrderBook(contract.Symbol)
	bestBid := ob.GetBestBuy()
	bestAsk := ob.GetBestSell()

	mid := s.priceOf(contract.Symbol)
	switch {
	case bestBid != nil && bestAsk != nil:
		mid = (bestBid.Price + bestAsk.Price) / 2
	case bestBid != nil:
		mid = bestBid.Price
	case bestAsk != nil:
		mid = bestAsk.Price
	}
	if mid <= 0 {
		mid = perpetualSimBasePrice
	}
	step := roundPerpetualPrice(math.Max(mid*0.0004, 0.5))
	if step <= 0 {
		step = 0.5
	}

	bids, asks := ob.Depth8Aggregate()

	// 买侧：从最低买档（或中间价下方）继续向下补齐，价格始终低于卖一不会交叉。
	if need := perpetualSimDepthLevels - len(bids); need > 0 {
		anchor := mid - step
		if len(bids) > 0 {
			anchor = bids[len(bids)-1][0] - step
		}
		for k := 0; k < need; k++ {
			price := roundPerpetualPrice(anchor - float64(k)*step)
			if price <= 0 {
				break
			}
			s.placeMakerOrder(contract, model.PerpetualOrderSideBuy, model.PerpetualPositionSideLong, price)
		}
	}

	// 卖侧：从最高卖档（或中间价上方）继续向上补齐，价格始终高于买一不会交叉。
	if need := perpetualSimDepthLevels - len(asks); need > 0 {
		anchor := mid + step
		if len(asks) > 0 {
			anchor = asks[len(asks)-1][0] + step
		}
		for k := 0; k < need; k++ {
			price := roundPerpetualPrice(anchor + float64(k)*step)
			s.placeMakerOrder(contract, model.PerpetualOrderSideSell, model.PerpetualPositionSideShort, price)
		}
	}
}

// placeMakerOrder 由对应方向的做市账户挂出一张限价单补充盘口深度。
// 保证金不足或越界时静默跳过，不阻塞做市循环。
func (s *PerpetualSimulateService) placeMakerOrder(contract *model.PerpetualContract, side model.PerpetualOrderSide, positionSide model.PerpetualPositionSide, price float64) {
	if price <= 0 {
		return
	}
	var uid uint64
	if side == model.PerpetualOrderSideBuy {
		uid = perpetualSimMakerBidUserIDs[rand.Intn(len(perpetualSimMakerBidUserIDs))]
	} else {
		uid = perpetualSimMakerAskUserIDs[rand.Intn(len(perpetualSimMakerAskUserIDs))]
	}

	leverage := perpetualSimMakerLeverage
	if contract.MaxLeverage > 0 && contract.MaxLeverage < leverage {
		leverage = contract.MaxLeverage
	}

	req := PerpetualCreateOrderRequest{
		Symbol:       contract.Symbol,
		Side:         side,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: positionSide,
		MarginMode:   model.PerpetualMarginModeIsolated,
		ReduceOnly:   false,
		Price:        price,
		Amount:       s.genMakerAmount(contract),
		Leverage:     leverage,
	}
	_, _ = s.orderSvc.CreateOrder(uid, req, s.priceOf(contract.Symbol))
}

// genMakerAmount 生成做市挂单数量，比吃单数量大很多，
// 使每档盘口都有足够深度，让用户市价全平/开仓可以一次成交完，不会因深度不足残留持仓。
func (s *PerpetualSimulateService) genMakerAmount(contract *model.PerpetualContract) float64 {
	amount := 0.5 + rand.Float64()*1.5 // 单档 0.5~2.0，8 档合计约 4~16，足以覆盖普通用户持仓
	if amount < contract.MinAmount {
		amount = contract.MinAmount
	}
	return roundPerpetualAmount(amount, contract.AmountPrecision)
}

// enabledContracts 返回参与模拟的合约集合，缺省回退到 BTCUSDT。
func (s *PerpetualSimulateService) enabledContracts() []model.PerpetualContract {
	list, err := s.contractRepo.ListEnabled()
	if err == nil && len(list) > 0 {
		return list
	}
	if contract, e := s.contractRepo.GetBySymbol(perpetualSimDefaultSymbol); e == nil && contract != nil {
		return []model.PerpetualContract{*contract}
	}
	return nil
}

// placeSmartOrder 针对单个合约提交一笔随机但参考盘口的订单。
func (s *PerpetualSimulateService) placeSmartOrder(contract *model.PerpetualContract) {
	if contract == nil || contract.Symbol == "" {
		return
	}
	// 随机流下单前先确保盘口两侧有深度，这样随机生成的 taker 单能尽量直接撮合，
	// 行为上更接近现货模拟服务的"读盘口后跨价"逻辑。
	s.maintainContractDepth(contract)
	uid := perpetualSimUserIDs[rand.Intn(len(perpetualSimUserIDs))]
	side, positionSide, price, mode := s.genSmartOrderPrice(contract.Symbol)
	amount := s.genAmount(contract)

	// 参考账户在该合约的当前持仓，补充平仓行为，避免持仓单边累积、耗尽保证金。
	if pos := s.activePosition(uid, contract.Symbol); pos != nil && pos.Amount > 0 {
		if positionSide != pos.PositionSide {
			// 反向单会被 normalizeSinglePositionIntent 自动转成 reduce-only 平仓，
			// 数量截断到持仓量，避免"平仓数量超过可平数量"被拒。
			amount = math.Min(amount, pos.Amount)
		} else if pos.Amount >= perpetualSimMaxPosition {
			// 同向加仓且持仓已达上限：强制反向 taker 平仓，让持仓回落。
			side, positionSide, price, mode = s.genReduceOrder(contract.Symbol, pos)
			amount = math.Min(amount, pos.Amount)
		}
	}

	amount = roundPerpetualAmount(amount, contract.AmountPrecision)
	if amount <= 0 {
		return
	}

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

	order, err := s.orderSvc.CreateOrder(uid, req, s.priceOf(contract.Symbol))
	if err != nil {
		fmt.Printf("[PERP-SIMULATE] fail | %-9s | %s | user=%d | %-4s | price=%.2f | amount=%.6f | err=%s\n",
			contract.Symbol, mode, uid, side, price, amount, err.Error())
	} else {
		fmt.Printf("[PERP-SIMULATE] ok   | %-9s | %s | user=%d | %-4s | price=%.2f | amount=%.6f | status=%d\n",
			contract.Symbol, mode, uid, side, price, amount, order.Status)
	}
	os.Stdout.Sync()
}

// genSmartOrderPrice chooses a maker or taker price from the perpetual order book.
// 大概率主动跨价吃单以提高成交率，少量补盘口为下一笔成交创造对手盘。
func (s *PerpetualSimulateService) genSmartOrderPrice(symbol string) (model.PerpetualOrderSide, model.PerpetualPositionSide, float64, string) {
	ob := perpetualEngine.GetOrderBook(symbol)
	bestBid := ob.GetBestBuy()
	bestAsk := ob.GetBestSell()

	switch {
	case bestBid != nil && bestAsk != nil:
		s.setPrice(symbol, roundPerpetualPrice((bestBid.Price+bestAsk.Price)/2))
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
		// 只有卖盘时，优先出主动买单吃掉对手盘。
		return model.PerpetualOrderSideBuy, model.PerpetualPositionSideLong, roundPerpetualPrice(bestAsk.Price + rand.Float64()*2), "SMART-TAKER"
	case bestBid != nil:
		// 只有买盘时，优先出主动卖单吃掉对手盘。
		return model.PerpetualOrderSideSell, model.PerpetualPositionSideShort, roundPerpetualPrice(bestBid.Price - rand.Float64()*2), "SMART-TAKER"
	default:
		return s.genBootstrapMakerOrder(symbol)
	}
}

// genBootstrapMakerOrder 在盘口为空时围绕当前模拟价铺出第一笔双边挂单。
func (s *PerpetualSimulateService) genBootstrapMakerOrder(symbol string) (model.PerpetualOrderSide, model.PerpetualPositionSide, float64, string) {
	base := s.priceOf(symbol)
	if rand.Intn(2) == 0 {
		price := base - 3 - rand.Float64()*10
		return model.PerpetualOrderSideBuy, model.PerpetualPositionSideLong, roundPerpetualPrice(price), "BOOTSTRAP"
	}
	price := base + 3 + rand.Float64()*10
	return model.PerpetualOrderSideSell, model.PerpetualPositionSideShort, roundPerpetualPrice(price), "BOOTSTRAP"
}

// activePosition 返回账户在指定合约的当前持仓（单向持仓模式下最多一个方向有量），无持仓返回 nil。
func (s *PerpetualSimulateService) activePosition(uid uint64, symbol string) *model.PerpetualPosition {
	if s.positionRepo == nil {
		return nil
	}
	list, err := s.positionRepo.ListByUser(uid, symbol)
	if err != nil {
		return nil
	}
	for i := range list {
		if list[i].Amount > 0 {
			return &list[i]
		}
	}
	return nil
}

// genReduceOrder 生成一笔主动跨价的反向平仓单，确保持仓能被成交平掉。
// 平多 = 主动卖出跨买盘；平空 = 主动买入跨卖盘。positionSide 取持仓的反向，
// 由 normalizeSinglePositionIntent 识别后自动转成 reduce-only 平仓。
func (s *PerpetualSimulateService) genReduceOrder(symbol string, pos *model.PerpetualPosition) (model.PerpetualOrderSide, model.PerpetualPositionSide, float64, string) {
	ob := perpetualEngine.GetOrderBook(symbol)
	if pos.PositionSide == model.PerpetualPositionSideLong {
		price := s.priceOf(symbol)
		if bestBid := ob.GetBestBuy(); bestBid != nil {
			price = bestBid.Price - rand.Float64()*1.5
		}
		return model.PerpetualOrderSideSell, model.PerpetualPositionSideShort, roundPerpetualPrice(price), "REDUCE-LONG"
	}
	price := s.priceOf(symbol)
	if bestAsk := ob.GetBestSell(); bestAsk != nil {
		price = bestAsk.Price + rand.Float64()*1.5
	}
	return model.PerpetualOrderSideBuy, model.PerpetualPositionSideLong, roundPerpetualPrice(price), "REDUCE-SHORT"
}

// priceOf 返回指定合约的当前模拟参考价；首次访问时优先用盘口中间价初始化，否则回退基准价。
func (s *PerpetualSimulateService) priceOf(symbol string) float64 {
	s.priceMu.RLock()
	if p, ok := s.lastPrices[symbol]; ok && p > 0 {
		s.priceMu.RUnlock()
		return p
	}
	s.priceMu.RUnlock()

	price := perpetualSimBasePrice
	ob := perpetualEngine.GetOrderBook(symbol)
	bestBid := ob.GetBestBuy()
	bestAsk := ob.GetBestSell()
	switch {
	case bestBid != nil && bestAsk != nil:
		price = roundPerpetualPrice((bestBid.Price + bestAsk.Price) / 2)
	case bestBid != nil:
		price = bestBid.Price
	case bestAsk != nil:
		price = bestAsk.Price
	}
	s.priceMu.Lock()
	s.lastPrices[symbol] = price
	s.priceMu.Unlock()
	return price
}

// setPrice 更新指定合约的模拟参考价。
func (s *PerpetualSimulateService) setPrice(symbol string, price float64) {
	if price > 0 {
		s.priceMu.Lock()
		s.lastPrices[symbol] = price
		s.priceMu.Unlock()
	}
}

// walkPrice 对合约模拟价做轻微随机游走，按价格比例缩放以适配任意价位合约。
// 盘口双边存在时 genSmartOrderPrice 会用中间价覆盖它，因此漂移会被盘口自动校正。
func (s *PerpetualSimulateService) walkPrice(symbol string) {
	price := s.priceOf(symbol)
	price += (rand.Float64() - 0.5) * (price * 0.0004)
	s.setPrice(symbol, roundPerpetualPrice(price))
}

// genAmount creates a valid simulated order amount based on contract precision.
func (s *PerpetualSimulateService) genAmount(contract *model.PerpetualContract) float64 {
	minAmount := math.Max(contract.MinAmount, perpetualSimMinAmount)
	maxAmount := math.Max(minAmount, perpetualSimMaxAmount)
	amount := minAmount + rand.Float64()*(maxAmount-minAmount)
	if rand.Intn(100) < 12 {
		amount = math.Max(minAmount, 0.02+rand.Float64()*0.08)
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
