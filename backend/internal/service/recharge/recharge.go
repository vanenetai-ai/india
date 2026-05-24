package recharge

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/india/betting/internal/config"
	"github.com/india/betting/internal/model"
)

// Service 充值 / 提现 / 老带新返利
type Service struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewService(db *gorm.DB, cfg *config.Config) *Service {
	return &Service{db: db, cfg: cfg}
}

// CreateRecharge 创建充值订单（演示项目下默认直接成功，触发余额 + 返利）
func (s *Service) CreateRecharge(userID string, amount float64, channel string) (*model.RechargeOrder, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be > 0")
	}
	order := &model.RechargeOrder{
		ID:      uuid.NewString(),
		UserID:  userID,
		Amount:  amount,
		Channel: channel,
		Status:  model.RechargeSuccess, // 演示版直接成功；接入真实支付时改为 pending
	}
	if err := s.db.Create(order).Error; err != nil {
		return nil, err
	}

	// 增加余额
	if err := s.db.Model(&model.User{}).Where("id = ?", userID).
		Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
		return nil, err
	}

	// 触发首充返利
	_ = s.triggerReferralReward(userID, amount)
	return order, nil
}

// triggerReferralReward 老带新首充返利
//   - 仅在被推荐人 first_recharged=false 时触发
//   - 返利倍率取推荐人的 tier
//   - 触发后 first_recharged=true
func (s *Service) triggerReferralReward(refereeID string, amount float64) error {
	var ref model.User
	if err := s.db.First(&ref, "id = ?", refereeID).Error; err != nil {
		return err
	}
	if ref.FirstRecharged {
		return nil
	}
	if ref.ReferrerID == "" {
		// 标记首充完成
		s.db.Model(&ref).Update("first_recharged", true)
		return nil
	}

	var referrer model.User
	if err := s.db.First(&referrer, "id = ?", ref.ReferrerID).Error; err != nil {
		// 推荐人无效，仅标记首充
		s.db.Model(&ref).Update("first_recharged", true)
		return err
	}

	rate := s.cfg.ReferralRateNormal
	switch referrer.Tier {
	case model.TierVIP:
		rate = s.cfg.ReferralRateVIP
	case model.TierPlatinum:
		rate = s.cfg.ReferralRatePlatinum
	}

	rewardAmt := amount * rate

	// 写入返利记录
	rr := &model.ReferralReward{
		ID:             uuid.NewString(),
		ReferrerID:     referrer.ID,
		RefereeID:      ref.ID,
		RechargeAmount: amount,
		RewardRate:     rate,
		RewardAmount:   rewardAmt,
		CreatedAt:      time.Now(),
	}
	if err := s.db.Create(rr).Error; err != nil {
		return err
	}
	// 加到推荐人余额
	if err := s.db.Model(&model.User{}).Where("id = ?", referrer.ID).
		Update("balance", gorm.Expr("balance + ?", rewardAmt)).Error; err != nil {
		return err
	}
	// 标记被推荐人首充完成
	return s.db.Model(&ref).Update("first_recharged", true).Error
}

// CreateWithdraw 创建提现订单（默认进审核）
func (s *Service) CreateWithdraw(userID string, amount float64, address string) (*model.WithdrawOrder, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be > 0")
	}
	if address == "" {
		return nil, errors.New("address required")
	}
	var u model.User
	if err := s.db.First(&u, "id = ?", userID).Error; err != nil {
		return nil, err
	}
	if u.Frozen {
		return nil, errors.New("account frozen")
	}
	if u.Balance < amount {
		return nil, errors.New("insufficient balance")
	}
	if err := s.db.Model(&u).Updates(map[string]interface{}{
		"balance":            gorm.Expr("balance - ?", amount),
		"last_withdraw_addr": address,
	}).Error; err != nil {
		return nil, err
	}
	order := &model.WithdrawOrder{
		ID:      uuid.NewString(),
		UserID:  userID,
		Amount:  amount,
		Address: address,
		Status:  model.WithdrawPending,
	}
	if err := s.db.Create(order).Error; err != nil {
		return nil, err
	}
	return order, nil
}

// ListReferralRewards 我的老带新记录
func (s *Service) ListReferralRewards(referrerID string, page, pageSize int) ([]model.ReferralReward, int64, float64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var list []model.ReferralReward
	var total int64
	q := s.db.Model(&model.ReferralReward{}).Where("referrer_id = ?", referrerID)
	q.Count(&total)
	if err := q.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, 0, err
	}
	var sum float64
	s.db.Model(&model.ReferralReward{}).Where("referrer_id = ?", referrerID).
		Select("COALESCE(SUM(reward_amount),0)").Row().Scan(&sum)
	return list, total, sum, nil
}
