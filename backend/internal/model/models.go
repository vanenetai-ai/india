package model

import (
	"time"

	"gorm.io/gorm"
)

// =====================================================
// 用户
// =====================================================

type UserTier int

const (
	TierNormal   UserTier = 0
	TierVIP      UserTier = 1
	TierPlatinum UserTier = 2
)

type User struct {
	ID           string   `gorm:"primaryKey;size:36"      json:"user_id"`
	Phone        string   `gorm:"uniqueIndex;size:32"     json:"phone"`
	PasswordHash string   `gorm:"size:128"                json:"-"`
	Nickname     string   `gorm:"size:64"                 json:"nickname"`
	InviteCode   string   `gorm:"uniqueIndex;size:16"     json:"invite_code"`
	ReferrerID   string   `gorm:"index;size:36"           json:"referrer_id"`
	Tier         UserTier `gorm:"default:0;index"         json:"tier"`
	Balance      float64  `gorm:"default:0"               json:"balance"`
	Frozen       bool     `gorm:"default:false;index"     json:"frozen"`
	IsAdmin      bool     `gorm:"default:false;index"     json:"is_admin"`

	// 已首充（用于老带新只触发一次）
	FirstRecharged bool `gorm:"default:false;index" json:"first_recharged"`

	// 风控字段
	InPointKillList  bool   `gorm:"default:false;index" json:"in_point_kill_list"`
	LastIP           string `gorm:"size:64;index"       json:"last_ip"`
	LastDevice       string `gorm:"size:128;index"      json:"last_device"`
	LastWithdrawAddr string `gorm:"size:128;index"      json:"last_withdraw_addr"`

	// 累计统计（避免每次 SUM 全表）
	TotalRecharge float64 `gorm:"default:0" json:"total_recharge"`
	TotalWithdraw float64 `gorm:"default:0" json:"total_withdraw"`
	TotalBet      float64 `gorm:"default:0" json:"total_bet"`
	TotalPayout   float64 `gorm:"default:0" json:"total_payout"`
	WinCount      int64   `gorm:"default:0" json:"win_count"`
	LoseCount     int64   `gorm:"default:0" json:"lose_count"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// LoginLog 登录历史（用于关联账号四维交叉判定 - 维度1+2）
type LoginLog struct {
	ID        uint      `gorm:"primaryKey"          json:"id"`
	UserID    string    `gorm:"index;size:36"       json:"user_id"`
	IP        string    `gorm:"size:64;index"       json:"ip"`
	Device    string    `gorm:"size:128;index"      json:"device"`
	UserAgent string    `gorm:"size:256"            json:"user_agent"`
	Success   bool      `gorm:"default:true;index"  json:"success"`
	CreatedAt time.Time `gorm:"index"               json:"created_at"`
}

// DeviceFingerprint 设备指纹聚合（一个设备/IP 在多账号上出现）
type DeviceFingerprint struct {
	ID         uint      `gorm:"primaryKey"          json:"id"`
	Device     string    `gorm:"size:128;index:idx_device_ip,priority:1" json:"device"`
	IP         string    `gorm:"size:64;index:idx_device_ip,priority:2"  json:"ip"`
	UserID     string    `gorm:"size:36;index"       json:"user_id"`
	HitCount   int       `gorm:"default:1"           json:"hit_count"`
	LastSeenAt time.Time `gorm:"index"               json:"last_seen_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// =====================================================
// 游戏期 / 投注 / 结果
// =====================================================

type GameKind string

const (
	GameWinGo    GameKind = "win_go"
	GameCoinToss GameKind = "coin_toss"
)

type BetStatus int

const (
	BetPending BetStatus = 0
	BetWin     BetStatus = 1
	BetLose    BetStatus = 2
	BetRefund  BetStatus = 3
)

// GameIssue 一期游戏（每期一个）
type GameIssue struct {
	ID         string    `gorm:"primaryKey;size:36" json:"id"`
	Kind       GameKind  `gorm:"size:16;index:idx_kind_drawn,priority:1" json:"kind"`
	IssueNo    string    `gorm:"uniqueIndex;size:32" json:"issue_no"`
	OpenAt     time.Time `json:"open_at"`
	CloseAt    time.Time `json:"close_at"` // 截止下注
	DrawAt     time.Time `gorm:"index:idx_kind_drawn,priority:2" json:"draw_at"`
	ResultJSON string    `gorm:"type:text" json:"result_json"`
	Closed     bool      `gorm:"default:false;index" json:"closed"`
	TotalIn    float64   `gorm:"default:0" json:"total_in"`
	TotalOut   float64   `gorm:"default:0" json:"total_out"`
	CreatedAt  time.Time `json:"created_at"`
}

// Bet 单笔下注（同时承载 WinGo / CoinToss）
type Bet struct {
	ID        string     `gorm:"primaryKey;size:36"  json:"bet_id"`
	UserID    string     `gorm:"index;size:36"       json:"user_id"`
	Kind      GameKind   `gorm:"size:16;index"       json:"kind"`
	IssueNo   string     `gorm:"index;size:32"       json:"issue_no"`
	OptionStr string     `gorm:"size:32"             json:"option"` // win_go: red/green/big/small/number; coin_toss: head/tail
	Number    int        `gorm:"default:-1"          json:"number"` // win_go 押数字时使用
	Amount    float64    `json:"amount"`
	Status    BetStatus  `gorm:"default:0;index"     json:"status"`
	Payout    float64    `json:"payout"`
	IP        string     `gorm:"size:64;index"       json:"ip"`
	Device    string     `gorm:"size:128;index"      json:"device"`
	CreatedAt time.Time  `gorm:"index"               json:"created_at"`
	SettledAt *time.Time `json:"settled_at"`
}

// =====================================================
// 充值 / 提现 / 返利
// =====================================================

type RechargeStatus int

const (
	RechargePending RechargeStatus = 0
	RechargeSuccess RechargeStatus = 1
	RechargeFail    RechargeStatus = 2
	RechargeReview  RechargeStatus = 3
)

type RechargeOrder struct {
	ID        string         `gorm:"primaryKey;size:36" json:"order_id"`
	UserID    string         `gorm:"index;size:36"      json:"user_id"`
	Amount    float64        `json:"amount"`
	Channel   string         `gorm:"size:16;index"      json:"channel"`
	Status    RechargeStatus `gorm:"default:0;index"    json:"status"`
	TxHash    string         `gorm:"size:128;index"     json:"tx_hash"`
	IP        string         `gorm:"size:64"            json:"ip"`
	Device    string         `gorm:"size:128"           json:"device"`
	CreatedAt time.Time      `gorm:"index"              json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type WithdrawStatus int

const (
	WithdrawPending  WithdrawStatus = 0
	WithdrawApproved WithdrawStatus = 1
	WithdrawRejected WithdrawStatus = 2
	WithdrawPaid     WithdrawStatus = 3
)

type WithdrawOrder struct {
	ID        string         `gorm:"primaryKey;size:36" json:"order_id"`
	UserID    string         `gorm:"index;size:36"      json:"user_id"`
	Amount    float64        `json:"amount"`
	Address   string         `gorm:"size:128;index"     json:"address"` // 关联账号维度3
	Status    WithdrawStatus `gorm:"default:0;index"    json:"status"`
	Reason    string         `gorm:"size:256"           json:"reason"`
	CreatedAt time.Time      `gorm:"index"              json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// ReferralReward 老带新返利（首充触发）
type ReferralReward struct {
	ID             string    `gorm:"primaryKey;size:36" json:"reward_id"`
	ReferrerID     string    `gorm:"index;size:36"      json:"referrer_id"`
	RefereeID      string    `gorm:"index;size:36"      json:"referee_id"`
	RechargeAmount float64   `json:"recharge_amount"`
	RewardRate     float64   `json:"reward_rate"`
	RewardAmount   float64   `json:"reward_amount"`
	CreatedAt      time.Time `gorm:"index"              json:"created_at"`
}

// =====================================================
// 风控
// =====================================================

// RiskConfig 单行风控配置
type RiskConfig struct {
	ID                         uint      `gorm:"primaryKey" json:"id"`
	WinGoKillRate              float64   `json:"win_go_kill_rate"`
	CoinTossBaseWinRate        float64   `json:"coin_toss_base_win_rate"`
	StreakPenaltyThreshold     int       `json:"streak_penalty_threshold"`
	UserRecentWinRateThreshold float64   `json:"user_recent_win_rate_threshold"`
	CircuitBreakerRatio        float64   `json:"circuit_breaker_ratio"`
	CircuitBreakerActive       bool      `json:"circuit_breaker_active"`
	UpdatedAt                  time.Time `json:"updated_at"`
}

// RiskAlert 风控告警（关联账号、对冲检测、熔断触发等）
type RiskAlert struct {
	ID        uint      `gorm:"primaryKey"          json:"id"`
	Kind      string    `gorm:"size:32;index"       json:"kind"` // related_user / hedge / circuit_breaker / win_rate
	Severity  string    `gorm:"size:16;index"       json:"severity"`
	UserID    string    `gorm:"size:36;index"       json:"user_id"`
	Detail    string    `gorm:"type:text"           json:"detail"`
	Resolved  bool      `gorm:"default:false;index" json:"resolved"`
	CreatedAt time.Time `gorm:"index"               json:"created_at"`
}

// PointKillEntry 点杀名单（独立表，便于审计）
type PointKillEntry struct {
	ID        uint      `gorm:"primaryKey"           json:"id"`
	UserID    string    `gorm:"uniqueIndex;size:36"  json:"user_id"`
	Reason    string    `gorm:"size:256"             json:"reason"`
	OperatorID string   `gorm:"size:36"              json:"operator_id"`
	CreatedAt time.Time `json:"created_at"`
}

// DailyFinanceSummary 每日财务汇总（用于熔断 80% 判断 + 仪表盘）
type DailyFinanceSummary struct {
	ID            uint      `gorm:"primaryKey"            json:"id"`
	Date          string    `gorm:"uniqueIndex;size:10"   json:"date"` // YYYY-MM-DD
	TotalRecharge float64   `gorm:"default:0"             json:"total_recharge"`
	TotalWithdraw float64   `gorm:"default:0"             json:"total_withdraw"`
	TotalBet      float64   `gorm:"default:0"             json:"total_bet"`
	TotalPayout   float64   `gorm:"default:0"             json:"total_payout"`
	NetProfit     float64   `gorm:"default:0"             json:"net_profit"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// AuditLog 管理操作日志
type AuditLog struct {
	ID        uint      `gorm:"primaryKey"     json:"id"`
	AdminID   string    `gorm:"index;size:36"  json:"admin_id"`
	Action    string    `gorm:"size:64;index"  json:"action"`
	Target    string    `gorm:"size:128"       json:"target"`
	Detail    string    `gorm:"type:text"      json:"detail"`
	IP        string    `gorm:"size:64"        json:"ip"`
	CreatedAt time.Time `gorm:"index"          json:"created_at"`
}

// AllModels 用于 AutoMigrate
func AllModels() []interface{} {
	return []interface{}{
		&User{},
		&LoginLog{},
		&DeviceFingerprint{},
		&GameIssue{},
		&Bet{},
		&RechargeOrder{},
		&WithdrawOrder{},
		&ReferralReward{},
		&RiskConfig{},
		&RiskAlert{},
		&PointKillEntry{},
		&DailyFinanceSummary{},
		&AuditLog{},
	}
}
