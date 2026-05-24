package game

import (
	"encoding/json"
	"errors"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/india/betting/internal/model"
)

// =====================================================
// Coin Toss 引擎（抛硬币）
// 仅 head/tail；赔率 1.95（净赔 0.95，留 5% 抽水可在风控调）
// =====================================================

const coinTossPayoutMultiplier = 1.95

// 允许下注档位
var coinTossAllowedTiers = []float64{1, 5, 10, 20, 100, 500, 1000}

// 单期同一用户最多连投档位上限（图片要求 4 期断投，这里以期内单笔限制实现简单版本）
const coinTossMaxConsecutivePeriods = 4

type CoinTossResult struct {
	Side string `json:"side"` // head / tail
}

type CoinTossEngine struct {
	db *gorm.DB
}

func NewCoinTossEngine(db *gorm.DB) *CoinTossEngine {
	return &CoinTossEngine{db: db}
}

// EnsureIssue 与 WinGo 一样，每分钟一期
func (e *CoinTossEngine) EnsureIssue(now time.Time) (*model.GameIssue, error) {
	no := CurrentIssueNo(model.GameCoinToss, now)
	var iss model.GameIssue
	err := e.db.Where("issue_no = ?", no).First(&iss).Error
	if err == nil {
		return &iss, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	open := now.Truncate(time.Minute)
	close := open.Add(56 * time.Second)
	draw := open.Add(time.Minute)
	iss = model.GameIssue{
		ID:      uuid.NewString(),
		Kind:    model.GameCoinToss,
		IssueNo: no,
		OpenAt:  open,
		CloseAt: close,
		DrawAt:  draw,
	}
	return &iss, e.db.Create(&iss).Error
}

// PlaceBet 接受 Coin Toss 下注
type CoinPlaceBetInput struct {
	UserID  string
	IssueNo string
	Side    string // head / tail
	Amount  float64
	IP      string
	Device  string
}

func (e *CoinTossEngine) PlaceBet(in CoinPlaceBetInput) (*model.Bet, error) {
	side := strings.ToLower(in.Side)
	if side != "head" && side != "tail" {
		return nil, errors.New("invalid side")
	}
	// Fixed Bet Tiers
	allowed := false
	for _, v := range coinTossAllowedTiers {
		if v == in.Amount {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, errors.New("amount must be one of 1,5,10,20,100,500,1000")
	}

	var iss model.GameIssue
	if err := e.db.Where("issue_no = ? AND kind = ?", in.IssueNo, model.GameCoinToss).First(&iss).Error; err != nil {
		return nil, errors.New("issue not found")
	}
	if time.Now().After(iss.CloseAt) {
		return nil, errors.New("issue closed for betting")
	}

	// 单期单一用户单一选项 —— 防对冲
	var sameIssue int64
	e.db.Model(&model.Bet{}).Where("user_id = ? AND issue_no = ? AND kind = ?",
		in.UserID, in.IssueNo, model.GameCoinToss).Count(&sameIssue)
	if sameIssue > 0 {
		return nil, errors.New("only one bet per issue")
	}

	// 连投上限：检查最近连续期数
	if streak := e.consecutiveBetStreak(in.UserID); streak >= coinTossMaxConsecutivePeriods {
		return nil, errors.New("consecutive bet limit reached, please wait")
	}

	// 余额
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
		Kind:      model.GameCoinToss,
		IssueNo:   in.IssueNo,
		OptionStr: side,
		Number:    -1,
		Amount:    in.Amount,
		Status:    model.BetPending,
		IP:        in.IP,
		Device:    in.Device,
	}
	if err := e.db.Create(bet).Error; err != nil {
		return nil, err
	}
	return bet, nil
}

// consecutiveBetStreak 用户从最近一期向前的连投期数
func (e *CoinTossEngine) consecutiveBetStreak(userID string) int {
	var bets []model.Bet
	e.db.Where("user_id = ? AND kind = ?", userID, model.GameCoinToss).
		Order("created_at DESC").Limit(coinTossMaxConsecutivePeriods + 1).Find(&bets)
	if len(bets) == 0 {
		return 0
	}
	streak := 1
	for i := 0; i < len(bets)-1; i++ {
		// 只要相邻两笔时间差小于 90s 视为连投
		if bets[i].CreatedAt.Sub(bets[i+1].CreatedAt) < 90*time.Second {
			streak++
		} else {
			break
		}
	}
	return streak
}

// PickResult 应用概率平滑：
//   1. base = baseWinRate（来自风控配置）
//   2. 若用户连胜 >= streakThreshold，则该用户胜率 -10%
//   3. 若用户近 20 局胜率 > userRecentWinRateThreshold，则胜率 -10%
//   4. 双方下注金额对比，平台优先选输方较多的一面（即赔付较少的一侧）
func (e *CoinTossEngine) PickResult(issueNo string, bets []model.Bet, baseWinRate float64,
	streakThreshold int, recentThreshold float64) (*CoinTossResult, error) {

	if len(bets) == 0 {
		// 无人下注，纯随机
		side := "head"
		if rand.Intn(2) == 1 {
			side = "tail"
		}
		return &CoinTossResult{Side: side}, nil
	}

	// 1) 计算两侧赔付（按 baseWinRate 调整），取平台净利更高的一侧
	headBet, tailBet := 0.0, 0.0
	for _, b := range bets {
		if strings.EqualFold(b.OptionStr, "head") {
			headBet += b.Amount
		} else {
			tailBet += b.Amount
		}
	}
	totalBet := headBet + tailBet
	headPayout := headBet * coinTossPayoutMultiplier
	tailPayout := tailBet * coinTossPayoutMultiplier
	headProfit := totalBet - headPayout
	tailProfit := totalBet - tailPayout

	// 2) 计算"用户惩戒"加权：当前期下注用户的连胜/近期胜率
	headUserPenalty := e.userPenaltyForSide(bets, "head", streakThreshold, recentThreshold)
	tailUserPenalty := e.userPenaltyForSide(bets, "tail", streakThreshold, recentThreshold)
	// 惩戒值越大，越应该让该侧输（即结果不选该侧）

	// 3) 综合分数：profit + penalty
	headScore := headProfit + headUserPenalty
	tailScore := tailProfit + tailUserPenalty

	// 4) 根据 baseWinRate 引入随机：用户整体胜率 = baseWinRate
	//    平台胜率 = 1 - baseWinRate
	//    若 base = 0.48 -> 52% 概率选平台优势侧
	platformAdvantageSide := "head"
	if tailScore > headScore {
		platformAdvantageSide = "tail"
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano())).Float64()
	side := platformAdvantageSide
	if r < baseWinRate {
		// 用户胜率窗口：选用户优势侧
		if platformAdvantageSide == "head" {
			side = "tail"
		} else {
			side = "head"
		}
	}
	return &CoinTossResult{Side: side}, nil
}

// userPenaltyForSide 估算押该侧的用户因连胜/胜率应当扣减的"应输金额"
func (e *CoinTossEngine) userPenaltyForSide(bets []model.Bet, side string,
	streakThreshold int, recentThreshold float64) float64 {

	penalty := 0.0
	for _, b := range bets {
		if !strings.EqualFold(b.OptionStr, side) {
			continue
		}
		// 连胜
		if e.userWinStreak(b.UserID, model.GameCoinToss) >= streakThreshold {
			penalty += b.Amount * 0.10
		}
		// 近期胜率
		if e.userRecentWinRate(b.UserID, model.GameCoinToss, 20) > recentThreshold {
			penalty += b.Amount * 0.10
		}
	}
	return penalty
}

// userWinStreak 计算某用户在某游戏的连胜数
func (e *CoinTossEngine) userWinStreak(userID string, kind model.GameKind) int {
	var bets []model.Bet
	e.db.Where("user_id = ? AND kind = ? AND status IN ?", userID, kind,
		[]model.BetStatus{model.BetWin, model.BetLose}).
		Order("created_at DESC").Limit(50).Find(&bets)
	streak := 0
	for _, b := range bets {
		if b.Status == model.BetWin {
			streak++
		} else {
			break
		}
	}
	return streak
}

// userRecentWinRate 最近 N 笔胜率
func (e *CoinTossEngine) userRecentWinRate(userID string, kind model.GameKind, n int) float64 {
	var bets []model.Bet
	e.db.Where("user_id = ? AND kind = ? AND status IN ?", userID, kind,
		[]model.BetStatus{model.BetWin, model.BetLose}).
		Order("created_at DESC").Limit(n).Find(&bets)
	if len(bets) == 0 {
		return 0
	}
	w := 0
	for _, b := range bets {
		if b.Status == model.BetWin {
			w++
		}
	}
	return float64(w) / float64(len(bets))
}

// SettleIssue 开奖并结算
func (e *CoinTossEngine) SettleIssue(issueNo string, baseWinRate float64,
	streakThreshold int, recentThreshold float64) (*CoinTossResult, error) {

	var iss model.GameIssue
	if err := e.db.Where("issue_no = ? AND kind = ?", issueNo, model.GameCoinToss).First(&iss).Error; err != nil {
		return nil, err
	}
	if iss.Closed {
		var res CoinTossResult
		_ = json.Unmarshal([]byte(iss.ResultJSON), &res)
		return &res, nil
	}

	var bets []model.Bet
	if err := e.db.Where("issue_no = ? AND kind = ?", issueNo, model.GameCoinToss).Find(&bets).Error; err != nil {
		return nil, err
	}

	res, err := e.PickResult(issueNo, bets, baseWinRate, streakThreshold, recentThreshold)
	if err != nil {
		return nil, err
	}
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
		payout := 0.0
		status := model.BetLose
		if strings.EqualFold(b.OptionStr, res.Side) {
			payout = b.Amount * coinTossPayoutMultiplier
			status = model.BetWin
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
