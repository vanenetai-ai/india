package risk

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/india/betting/internal/model"
)

// Service 风控 / 关联用户 / 熔断 / 点杀
type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// =====================================================
// 风控配置
// =====================================================

// GetRiskConfig 读取唯一一行风控配置
func (s *Service) GetRiskConfig() (*model.RiskConfig, error) {
	var rc model.RiskConfig
	if err := s.db.First(&rc).Error; err != nil {
		return nil, err
	}
	return &rc, nil
}

// UpdateRiskConfig 更新风控配置（带值范围校验）
func (s *Service) UpdateRiskConfig(in model.RiskConfig) (*model.RiskConfig, error) {
	if in.WinGoKillRate < 0.01 || in.WinGoKillRate > 0.95 {
		return nil, errors.New("win_go_kill_rate must in [0.01, 0.95]")
	}
	if in.CoinTossBaseWinRate < 0.45 || in.CoinTossBaseWinRate > 0.49 {
		return nil, errors.New("coin_toss_base_win_rate must in [0.45, 0.49]")
	}
	if in.StreakPenaltyThreshold < 1 {
		in.StreakPenaltyThreshold = 3
	}
	if in.UserRecentWinRateThreshold <= 0 || in.UserRecentWinRateThreshold > 1 {
		in.UserRecentWinRateThreshold = 0.55
	}
	if in.CircuitBreakerRatio <= 0 || in.CircuitBreakerRatio > 1 {
		in.CircuitBreakerRatio = 0.8
	}

	var rc model.RiskConfig
	if err := s.db.First(&rc).Error; err != nil {
		return nil, err
	}
	rc.WinGoKillRate = in.WinGoKillRate
	rc.CoinTossBaseWinRate = in.CoinTossBaseWinRate
	rc.StreakPenaltyThreshold = in.StreakPenaltyThreshold
	rc.UserRecentWinRateThreshold = in.UserRecentWinRateThreshold
	rc.CircuitBreakerRatio = in.CircuitBreakerRatio
	rc.CircuitBreakerActive = in.CircuitBreakerActive
	rc.UpdatedAt = time.Now()
	if err := s.db.Save(&rc).Error; err != nil {
		return nil, err
	}
	return &rc, nil
}

// =====================================================
// 熔断检查
// =====================================================

// CircuitBreakerCheck 当日总出金/入金 > ratio 时自动启用熔断
func (s *Service) CircuitBreakerCheck() (bool, error) {
	rc, err := s.GetRiskConfig()
	if err != nil {
		return false, err
	}
	start := startOfDay(time.Now())
	var inSum, outSum float64
	s.db.Model(&model.RechargeOrder{}).Where("status = ? AND created_at >= ?",
		model.RechargeSuccess, start).Select("COALESCE(SUM(amount),0)").Row().Scan(&inSum)
	s.db.Model(&model.WithdrawOrder{}).Where("status IN ? AND created_at >= ?",
		[]model.WithdrawStatus{model.WithdrawApproved, model.WithdrawPaid}, start).
		Select("COALESCE(SUM(amount),0)").Row().Scan(&outSum)

	active := inSum > 0 && outSum/inSum >= rc.CircuitBreakerRatio
	if active != rc.CircuitBreakerActive {
		rc.CircuitBreakerActive = active
		rc.UpdatedAt = time.Now()
		s.db.Save(rc)
	}
	return active, nil
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// =====================================================
// 点杀名单 / 冻结
// =====================================================

// SetPointKill 加入 / 移出点杀名单
func (s *Service) SetPointKill(userID string, add bool) error {
	return s.db.Model(&model.User{}).Where("id = ?", userID).
		Update("in_point_kill_list", add).Error
}

// ToggleFreeze 冻结 / 解冻
func (s *Service) ToggleFreeze(userID string, freeze bool) error {
	return s.db.Model(&model.User{}).Where("id = ?", userID).
		Update("frozen", freeze).Error
}

// =====================================================
// 关联用户检测（核心反多开 / 反作弊）
// 维度：device / ip / withdraw_address / hedge_pattern
// =====================================================

type RelatedUser struct {
	UserID     string   `json:"user_id"`
	Phone      string   `json:"phone"`
	MatchTypes []string `json:"match_types"`
	Confidence float64  `json:"confidence"`
}

// FindRelated 查询与目标用户疑似关联的账号
func (s *Service) FindRelated(userID string) ([]RelatedUser, error) {
	var u model.User
	if err := s.db.First(&u, "id = ?", userID).Error; err != nil {
		return nil, err
	}

	related := map[string]*RelatedUser{}

	add := func(other model.User, kind string, weight float64) {
		if other.ID == u.ID {
			return
		}
		if r, ok := related[other.ID]; ok {
			r.MatchTypes = append(r.MatchTypes, kind)
			r.Confidence += weight
			if r.Confidence > 1 {
				r.Confidence = 1
			}
			return
		}
		related[other.ID] = &RelatedUser{
			UserID:     other.ID,
			Phone:      other.Phone,
			MatchTypes: []string{kind},
			Confidence: weight,
		}
	}

	// 1) 设备指纹
	if u.LastDevice != "" {
		var list []model.User
		s.db.Where("last_device = ? AND id <> ?", u.LastDevice, u.ID).Find(&list)
		for _, x := range list {
			add(x, "device", 0.5)
		}
	}
	// 2) IP（弱信号）
	if u.LastIP != "" {
		var list []model.User
		s.db.Where("last_ip = ? AND id <> ?", u.LastIP, u.ID).Find(&list)
		for _, x := range list {
			add(x, "ip", 0.2)
		}
	}
	// 3) 提现地址（强信号）
	if u.LastWithdrawAddr != "" {
		var list []model.User
		s.db.Where("last_withdraw_addr = ? AND id <> ?", u.LastWithdrawAddr, u.ID).Find(&list)
		for _, x := range list {
			add(x, "withdraw_address", 0.8)
		}
	}
	// 4) 对冲模式（同期同游戏押相反方向且金额接近）
	hedge := s.findHedgePartners(userID)
	for otherID, score := range hedge {
		var ou model.User
		if err := s.db.First(&ou, "id = ?", otherID).Error; err != nil {
			continue
		}
		add(ou, "hedge_pattern", score)
	}

	// 排序：置信度由高到低
	out := make([]RelatedUser, 0, len(related))
	for _, r := range related {
		out = append(out, *r)
	}
	// 简单按 Confidence 降序
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Confidence > out[i].Confidence {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out, nil
}

// findHedgePartners 找到与 userID 同期下相反方向的用户，按命中次数加权
func (s *Service) findHedgePartners(userID string) map[string]float64 {
	scores := map[string]float64{}
	var myBets []model.Bet
	s.db.Where("user_id = ?", userID).Order("created_at DESC").Limit(200).Find(&myBets)
	if len(myBets) == 0 {
		return scores
	}

	for _, mb := range myBets {
		// 在同一期、同种游戏、相反方向、金额接近的下注
		var others []model.Bet
		opp := oppositeOption(mb.Kind, mb.OptionStr, mb.Number)
		if opp == "" {
			continue
		}
		s.db.Where("kind = ? AND issue_no = ? AND user_id <> ? AND option_str = ?",
			mb.Kind, mb.IssueNo, userID, opp).Find(&others)
		for _, ob := range others {
			// 金额相差 <= 5%
			if mb.Amount == 0 {
				continue
			}
			ratio := ob.Amount / mb.Amount
			if ratio < 0.95 || ratio > 1.05 {
				continue
			}
			scores[ob.UserID] += 0.1
			if scores[ob.UserID] > 1 {
				scores[ob.UserID] = 1
			}
		}
	}
	return scores
}

// oppositeOption 同一游戏下的相反选项
func oppositeOption(kind model.GameKind, opt string, _ int) string {
	switch kind {
	case model.GameCoinToss:
		if opt == "head" {
			return "tail"
		}
		if opt == "tail" {
			return "head"
		}
	case model.GameWinGo:
		switch opt {
		case "red":
			return "green"
		case "green":
			return "red"
		case "big":
			return "small"
		case "small":
			return "big"
		}
	}
	return ""
}

// =====================================================
// 仪表盘
// =====================================================

type DashboardStats struct {
	TodayRecharge        float64 `json:"today_recharge"`
	TodayWithdraw        float64 `json:"today_withdraw"`
	TodayBetAmount       float64 `json:"today_bet_amount"`
	TodayPayout          float64 `json:"today_payout"`
	TodayNetProfit       float64 `json:"today_net_profit"`
	ActiveUsers          int64   `json:"active_users"`
	NewUsers             int64   `json:"new_users"`
	CircuitBreakerActive bool    `json:"circuit_breaker_active"`
}

// Dashboard 当日核心指标
func (s *Service) Dashboard() (*DashboardStats, error) {
	start := startOfDay(time.Now())
	var st DashboardStats

	s.db.Model(&model.RechargeOrder{}).Where("status = ? AND created_at >= ?",
		model.RechargeSuccess, start).Select("COALESCE(SUM(amount),0)").Row().Scan(&st.TodayRecharge)
	s.db.Model(&model.WithdrawOrder{}).Where("status IN ? AND created_at >= ?",
		[]model.WithdrawStatus{model.WithdrawApproved, model.WithdrawPaid}, start).
		Select("COALESCE(SUM(amount),0)").Row().Scan(&st.TodayWithdraw)

	s.db.Model(&model.Bet{}).Where("created_at >= ?", start).
		Select("COALESCE(SUM(amount),0)").Row().Scan(&st.TodayBetAmount)
	s.db.Model(&model.Bet{}).Where("created_at >= ?", start).
		Select("COALESCE(SUM(payout),0)").Row().Scan(&st.TodayPayout)
	st.TodayNetProfit = st.TodayBetAmount - st.TodayPayout

	s.db.Model(&model.User{}).Where("created_at >= ?", start).Count(&st.NewUsers)
	s.db.Model(&model.Bet{}).Where("created_at >= ?", start).
		Distinct("user_id").Count(&st.ActiveUsers)

	rc, _ := s.GetRiskConfig()
	if rc != nil {
		st.CircuitBreakerActive = rc.CircuitBreakerActive
	}
	return &st, nil
}
