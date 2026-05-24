package auth

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/india/betting/internal/config"
	"github.com/india/betting/internal/middleware"
	"github.com/india/betting/internal/model"
)

// Service 提供用户注册 / 登录
type Service struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewService(db *gorm.DB, cfg *config.Config) *Service {
	return &Service{db: db, cfg: cfg}
}

// genInviteCode 生成 8 位邀请码（确保不冲突）
func (s *Service) genInviteCode() (string, error) {
	for i := 0; i < 5; i++ {
		buf := make([]byte, 5)
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		code := strings.ToUpper(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf))[:8]
		var c int64
		s.db.Model(&model.User{}).Where("invite_code = ?", code).Count(&c)
		if c == 0 {
			return code, nil
		}
	}
	return "", errors.New("failed to generate invite code")
}

// RegisterInput 注册输入
type RegisterInput struct {
	Phone             string
	Password          string
	InviteCode        string
	DeviceFingerprint string
	IP                string
}

// AuthResult 注册/登录返回
type AuthResult struct {
	User      *model.User
	Token     string
	ExpiresAt int64
}

// Register 注册新用户
func (s *Service) Register(in RegisterInput) (*AuthResult, error) {
	if len(in.Phone) < 6 || len(in.Password) < 6 {
		return nil, errors.New("phone or password too short")
	}

	// 是否已注册
	var exists int64
	s.db.Model(&model.User{}).Where("phone = ?", in.Phone).Count(&exists)
	if exists > 0 {
		return nil, errors.New("phone already registered")
	}

	// 解析邀请码 -> referrer
	var referrerID string
	if in.InviteCode != "" {
		var ref model.User
		if err := s.db.Where("invite_code = ?", strings.ToUpper(in.InviteCode)).First(&ref).Error; err == nil {
			referrerID = ref.ID
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	code, err := s.genInviteCode()
	if err != nil {
		return nil, err
	}

	u := &model.User{
		ID:           uuid.NewString(),
		Phone:        in.Phone,
		PasswordHash: string(hash),
		Nickname:     "User" + uuid.NewString()[:6],
		InviteCode:   code,
		ReferrerID:   referrerID,
		Tier:         model.TierNormal,
		LastIP:       in.IP,
		LastDevice:   in.DeviceFingerprint,
	}
	if err := s.db.Create(u).Error; err != nil {
		return nil, err
	}

	token, exp, err := middleware.SignToken(s.cfg.JWTSecret, u.ID, u.IsAdmin, s.cfg.JWTExpireHours)
	if err != nil {
		return nil, err
	}
	return &AuthResult{User: u, Token: token, ExpiresAt: exp}, nil
}

// LoginInput 登录输入
type LoginInput struct {
	Phone             string
	Password          string
	DeviceFingerprint string
	IP                string
}

// Login 登录
func (s *Service) Login(in LoginInput) (*AuthResult, error) {
	var u model.User
	if err := s.db.Where("phone = ?", in.Phone).First(&u).Error; err != nil {
		return nil, errors.New("invalid credentials")
	}
	if u.Frozen {
		return nil, errors.New("account frozen")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// 更新设备 / IP（用于关联用户检测）
	updates := map[string]interface{}{}
	if in.IP != "" {
		updates["last_ip"] = in.IP
	}
	if in.DeviceFingerprint != "" {
		updates["last_device"] = in.DeviceFingerprint
	}
	if len(updates) > 0 {
		s.db.Model(&u).Updates(updates)
	}

	token, exp, err := middleware.SignToken(s.cfg.JWTSecret, u.ID, u.IsAdmin, s.cfg.JWTExpireHours)
	if err != nil {
		return nil, err
	}
	return &AuthResult{User: &u, Token: token, ExpiresAt: exp}, nil
}
