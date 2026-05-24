package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/india/betting/internal/model"
)

// =====================================================
// Win Go 引擎（红绿 / 大小双色）
// 数字 0-9
//   红：1,3,5,7,9   绿：0,2,4,6,8（0 与 5 视为混合大奖）
//   大：5-9         小：0-4
// 赔率（净盈利倍数）：
//   number  : x9
//   red/green: x2
//   big/small: x2
// =====================================================

// 单数字赔率
const numberPayoutMultiplier = 9.0
const colorPayoutMultiplier = 2.0
const sizeColorPayoutMultiplier = 2.0

// WinGoResult 开奖结果（写入 GameIssue.ResultJSON）
type WinGoResult struct {
	Number int    `json:"number"`
	Color  string `json:"color"`
	Size   string `json:"size"`
}

// WinGoEngine 实现：Hard Kill / Point Kill / Smooth Selection
type WinGoEngine struct {
	db *gorm.DB
}

func NewWinGoEngine(db *gorm.DB) *WinGoEngine {
	return &WinGoEngine{db: db}
}

// numberColor 判断单一数字属于红/绿
func numberColor(n int) string {
	// 0 与 5 视为"混合"——但归类时，按印度玩法：0 红绿都赔半倍，5 视为绿；这里简化为 0->mixed, 5->mixed
	// 仅在结算时使用，引擎只需 red/green 集合判断
	if n == 0 || n == 5 {
		return "mixed"
	}
	if n%2 == 1 {
		return "red"
	}
	return "green"
}

func numberSize(n int) string {
	if n >= 5 {
		return "big"
	}
	return "small"
}

// CalcProfitArray 在投注池基础上，计算 [n=0..9] 每个开奖数字下的平台净利润
//   平台净利润 = 总投注额 - 命中投注的赔付
func (e *WinGoEngine) CalcProfitArray(bets []model.Bet) [10]float64 {
	var profit [10]float64

	totalIn := 0.0
	for _, b := range bets {
		totalIn += b.Amount
	}

	for n := 0; n < 10; n++ {
		payout := 0.0
		col := numberColor(n)
		sz := numberSize(n)
		for _, b := range bets {
			switch strings.ToLower(b.OptionStr) {
			case "number":
				if b.Number == n {
					payout += b.Amount * numberPayoutMultiplier
				}
			case "red":
				if col == "red" {
					payout += b.Amount * colorPayoutMultiplier
				} else if col == "mixed" {
					payout += b.Amount * 1.5 // 混合半赔
				}
			case "green":
				if col == "green" {
					payout += b.Amount * colorPayoutMultiplier
				} else if col == "mixed" {
					payout += b.Amount * 1.5
				}
			case "big":
				if sz == "big" {
					payout += b.Amount * sizeColorPayoutMultiplier
				}
			case "small":
				if sz == "small" {
					payout += b.Amount * sizeColorPayoutMultiplier
				}
			}
		}
		profit[n] = totalIn - payout
	}
	return profit
}

// PickResult 按风控参数挑选开奖数字。
// 流程：
//   0. 计算 ProfitArray
//   1. Hard Kill   ：保留 profit/totalBet >= killRate 的候选
//   2. Point Kill  ：剔除点杀名单 UID 押中的数字
//   3. Smooth      ：剔除会形成长龙的数字（>=3 期同色）
//   4. 防漏算补丁 ：候选为空时，强制 max(profit)
//   5. 候选中再随机
func (e *WinGoEngine) PickResult(issueNo string, bets []model.Bet, killRate float64, recentColors []string) (*WinGoResult, error) {
	profit := e.CalcProfitArray(bets)
	totalBet := 0.0
	for _, b := range bets {
		totalBet += b.Amount
	}

	// Step 1 - Hard Kill：要求净利润 >= totalBet * killRate
	threshold := totalBet * killRate
	candidates := make([]int, 0, 10)
	for n, p := range profit {
		if p >= threshold {
			candidates = append(candidates, n)
		}
	}

	// Step 2 - Point Kill：剔除点杀名单用户押中的数字
	if len(candidates) > 0 {
		killed := e.computePointKillNumbers(bets)
		filtered := candidates[:0:0]
		for _, n := range candidates {
			if !killed[n] {
				filtered = append(filtered, n)
			}
		}
		if len(filtered) > 0 {
			candidates = filtered
		}
	}

	// Step 3 - Smooth：剔除会形成 >=3 期同色长龙的数字
	if len(candidates) > 1 && len(recentColors) >= 2 {
		last := recentColors[len(recentColors)-1]
		secondLast := recentColors[len(recentColors)-2]
		if last == secondLast && last != "mixed" {
			filtered := candidates[:0:0]
			for _, n := range candidates {
				if numberColor(n) != last {
					filtered = append(filtered, n)
				}
			}
			if len(filtered) > 0 {
				candidates = filtered
			}
		}
	}

	// Step 4 - 防漏算补丁：候选为空，强制选 max(profit)
	if len(candidates) == 0 {
		max := profit[0]
		idx := 0
		for n := 1; n < 10; n++ {
			if profit[n] > max {
				max = profit[n]
				idx = n
			}
		}
		candidates = []int{idx}
	}

	// Step 5 - 候选中按 profit 降序加权随机：profit 越高被选中概率越大
	sort.SliceStable(candidates, func(i, j int) bool {
		return profit[candidates[i]] > profit[candidates[j]]
	})
	pick := weightedPick(candidates, profit)

	res := &WinGoResult{
		Number: pick,
		Color:  numberColor(pick),
		Size:   numberSize(pick),
	}
	return res, nil
}

// computePointKillNumbers 返回点杀名单用户押中的数字集合
// 命中规则：押 number=k -> 屏蔽 k；押 red -> 屏蔽所有 red 数字；以此类推
func (e *WinGoEngine) computePointKillNumbers(bets []model.Bet) map[int]bool {
	killed := map[int]bool{}
	if len(bets) == 0 {
		return killed
	}
	// 收集涉及的用户
	uids := make([]string, 0, len(bets))
	uniq := map[string]struct{}{}
	for _, b := range bets {
		if _, ok := uniq[b.UserID]; !ok {
			uniq[b.UserID] = struct{}{}
			uids = append(uids, b.UserID)
		}
	}
	if len(uids) == 0 {
		return killed
	}
	var pkUsers []model.User
	e.db.Where("id IN ? AND in_point_kill_list = ?", uids, true).Find(&pkUsers)
	pkSet := map[string]struct{}{}
	for _, u := range pkUsers {
		pkSet[u.ID] = struct{}{}
	}
	if len(pkSet) == 0 {
		return killed
	}
	for _, b := range bets {
		if _, ok := pkSet[b.UserID]; !ok {
			continue
		}
		switch strings.ToLower(b.OptionStr) {
		case "number":
			if b.Number >= 0 && b.Number <= 9 {
				killed[b.Number] = true
			}
		case "red":
			for n := 0; n < 10; n++ {
				if numberColor(n) == "red" {
					killed[n] = true
				}
			}
		case "green":
			for n := 0; n < 10; n++ {
				if numberColor(n) == "green" {
					killed[n] = true
				}
			}
		case "big":
			for n := 5; n < 10; n++ {
				killed[n] = true
			}
		case "small":
			for n := 0; n < 5; n++ {
				killed[n] = true
			}
		}
	}
	return killed
}

// weightedPick 按 profit 加权随机
func weightedPick(candidates []int, profit [10]float64) int {
	if len(candidates) == 1 {
		return candidates[0]
	}
	// 平移到非负
	min := profit[candidates[0]]
	for _, n := range candidates {
		if profit[n] < min {
			min = profit[n]
		}
	}
	sum := 0.0
	weights := make([]float64, len(candidates))
	for i, n := range candidates {
		w := profit[n] - min + 1.0
		weights[i] = w
		sum += w
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano())).Float64() * sum
	acc := 0.0
	for i, w := range weights {
		acc += w
		if r <= acc {
			return candidates[i]
		}
	}
	return candidates[len(candidates)-1]
}

// =====================================================
// 期次 / 投注 / 结算
// =====================================================

// CurrentIssueNo 生成当前期号（每分钟一期）：YYYYMMDDHHmm
func CurrentIssueNo(kind model.GameKind, t time.Time) string {
	prefix := "WG"
	if kind == model.GameCoinToss {
		prefix = "CT"
	}
	return fmt.Sprintf("%s%s", prefix, t.UTC().Format("200601021504"))
}

// EnsureIssue 确保当前期次存在
func (e *WinGoEngine) EnsureIssue(now time.Time) (*model.GameIssue, error) {
	no := CurrentIssueNo(model.GameWinGo, now)
	var iss model.GameIssue
	err := e.db.Where("issue_no = ?", no).First(&iss).Error
	if err == nil {
		return &iss, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	open := now.Truncate(time.Minute)
	close := open.Add(56 * time.Second) // 前 56s 接受下注
	draw := open.Add(time.Minute)        // 第 60s 开奖
	iss = model.GameIssue{
		ID:      uuid.NewString(),
		Kind:    model.GameWinGo,
		IssueNo: no,
		OpenAt:  open,
		CloseAt: close,
		DrawAt:  draw,
	}
	return &iss, e.db.Create(&iss).Error
}

// PlaceBet 接受下注（必须在 close_at 之前）
type PlaceBetInput struct {
	UserID  string
	IssueNo string
	Option  string // red/green/big/small/number
	Number  int
	Amount  float64
	IP      string
	Device  string
}

func (e *WinGoEngine) PlaceBet(in PlaceBetInput) (*model.Bet, error) {
	if in.Amount <= 0 {
		return nil, errors.New("amount must be > 0")
	}
	opt := strings.ToLower(in.Option)
	switch opt {
	case "red", "green", "big", "small":
	case "number":
		if in.Number < 0 || in.Number > 9 {
			return nil, errors.New("number out of range")
		}
	default:
		return nil, errors.New("invalid option")
	}

	var iss model.GameIssue
	if err := e.db.Where("issue_no = ? AND kind = ?", in.IssueNo, model.GameWinGo).First(&iss).Error; err != nil {
		return nil, errors.New("issue not found")
	}
	if time.Now().After(iss.CloseAt) {
		return nil, errors.New("issue closed for betting")
	}

	// 扣余额
	var u model.User
	if err := e.db.First(&u, "id = ?", in.UserID).Error; err != nil {
		return nil, err
	}
	if u.Frozen {
		return nil, errors.New("account frozen")
	}
	if u.Balance < in.Amount {
		return nil, errors.New("insufficient balance")
	}
	if err := e.db.Model(&u).Update("balance", gorm.Expr("balance - ?", in.Amount)).Error; err != nil {
		return nil, err
	}

	bet := &model.Bet{
		ID:        uuid.NewString(),
		UserID:    in.UserID,
		Kind:      model.GameWinGo,
		IssueNo:   in.IssueNo,
		OptionStr: opt,
		Number:    -1,
		Amount:    in.Amount,
		Status:    model.BetPending,
		IP:        in.IP,
		Device:    in.Device,
	}
	if opt == "number" {
		bet.Number = in.Number
	}
	if err := e.db.Create(bet).Error; err != nil {
		return nil, err
	}
	return bet, nil
}

// SettleIssue 开奖并结算（应在 DrawAt 触发）
func (e *WinGoEngine) SettleIssue(issueNo string, killRate float64) (*WinGoResult, error) {
	var iss model.GameIssue
	if err := e.db.Where("issue_no = ? AND kind = ?", issueNo, model.GameWinGo).First(&iss).Error; err != nil {
		return nil, err
	}
	if iss.Closed {
		var res WinGoResult
		_ = json.Unmarshal([]byte(iss.ResultJSON), &res)
		return &res, nil
	}

	var bets []model.Bet
	if err := e.db.Where("issue_no = ? AND kind = ?", issueNo, model.GameWinGo).Find(&bets).Error; err != nil {
		return nil, err
	}

	// 获取最近 5 期颜色（用于 Smooth Selection）
	var recent []model.GameIssue
	e.db.Where("kind = ? AND closed = ?", model.GameWinGo, true).
		Order("draw_at DESC").Limit(5).Find(&recent)
	colors := make([]string, 0, len(recent))
	for i := len(recent) - 1; i >= 0; i-- {
		var r WinGoResult
		_ = json.Unmarshal([]byte(recent[i].ResultJSON), &r)
		colors = append(colors, r.Color)
	}

	res, err := e.PickResult(issueNo, bets, killRate, colors)
	if err != nil {
		return nil, err
	}

	// 写回结果 + 结算
	resBytes, _ := json.Marshal(res)
	now := time.Now()
	if err := e.db.Model(&iss).Updates(map[string]interface{}{
		"closed":      true,
		"draw_at":     now,
		"result_json": string(resBytes),
	}).Error; err != nil {
		return nil, err
	}

	for _, b := range bets {
		payout := computeWinGoPayout(b, *res)
		status := model.BetLose
		if payout > 0 {
			status = model.BetWin
			// 派发到用户余额
			e.db.Model(&model.User{}).Where("id = ?", b.UserID).
				Update("balance", gorm.Expr("balance + ?", payout))
		}
		settled := time.Now()
		e.db.Model(&model.Bet{}).Where("id = ?", b.ID).Updates(map[string]interface{}{
			"status":     status,
			"payout":     payout,
			"settled_at": settled,
		})
	}
	return res, nil
}

// computeWinGoPayout 单笔下注根据结果计算赔付
func computeWinGoPayout(b model.Bet, r WinGoResult) float64 {
	switch strings.ToLower(b.OptionStr) {
	case "number":
		if b.Number == r.Number {
			return b.Amount * numberPayoutMultiplier
		}
	case "red":
		if r.Color == "red" {
			return b.Amount * colorPayoutMultiplier
		}
		if r.Color == "mixed" {
			return b.Amount * 1.5
		}
	case "green":
		if r.Color == "green" {
			return b.Amount * colorPayoutMultiplier
		}
		if r.Color == "mixed" {
			return b.Amount * 1.5
		}
	case "big":
		if r.Size == "big" {
			return b.Amount * sizeColorPayoutMultiplier
		}
	case "small":
		if r.Size == "small" {
			return b.Amount * sizeColorPayoutMultiplier
		}
	}
	return 0
}
