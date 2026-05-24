package game

import (
	"log"
	"time"

	"gorm.io/gorm"

	"github.com/india/betting/internal/model"
)

// Scheduler 周期性开奖调度
type Scheduler struct {
	db       *gorm.DB
	winGo    *WinGoEngine
	coinToss *CoinTossEngine

	// 风控读取器（避免循环依赖，使用回调）
	getRiskConfig func() (*model.RiskConfig, error)

	stopCh chan struct{}
}

func NewScheduler(db *gorm.DB, wg *WinGoEngine, ct *CoinTossEngine,
	getRiskConfig func() (*model.RiskConfig, error)) *Scheduler {
	return &Scheduler{
		db:            db,
		winGo:         wg,
		coinToss:      ct,
		getRiskConfig: getRiskConfig,
		stopCh:        make(chan struct{}),
	}
}

// Start 后台 goroutine：每 5 秒检查一次，开奖到期的期次
func (s *Scheduler) Start() {
	go s.loop()
}

func (s *Scheduler) Stop() { close(s.stopCh) }

func (s *Scheduler) loop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// 启动时先确保当前期存在
	now := time.Now()
	_, _ = s.winGo.EnsureIssue(now)
	_, _ = s.coinToss.EnsureIssue(now)

	for {
		select {
		case <-s.stopCh:
			return
		case t := <-ticker.C:
			s.tick(t)
		}
	}
}

func (s *Scheduler) tick(now time.Time) {
	rc, err := s.getRiskConfig()
	if err != nil || rc == nil {
		log.Printf("[scheduler] read risk config failed: %v", err)
		return
	}

	// 1. 结算所有 draw_at 已到、未关闭的期次
	var due []model.GameIssue
	s.db.Where("closed = ? AND draw_at <= ?", false, now).Find(&due)
	for _, iss := range due {
		switch iss.Kind {
		case model.GameWinGo:
			if _, err := s.winGo.SettleIssue(iss.IssueNo, rc.WinGoKillRate); err != nil {
				log.Printf("[scheduler] settle win_go %s err: %v", iss.IssueNo, err)
			}
		case model.GameCoinToss:
			if _, err := s.coinToss.SettleIssue(iss.IssueNo, rc.CoinTossBaseWinRate,
				rc.StreakPenaltyThreshold, rc.UserRecentWinRateThreshold); err != nil {
				log.Printf("[scheduler] settle coin_toss %s err: %v", iss.IssueNo, err)
			}
		}
	}

	// 2. 确保当前期次（每分钟刷一次）
	_, _ = s.winGo.EnsureIssue(now)
	_, _ = s.coinToss.EnsureIssue(now)
}
