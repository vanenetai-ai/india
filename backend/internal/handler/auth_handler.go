package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/india/betting/internal/service/auth"
)

type AuthHandler struct {
	svc *auth.Service
}

func NewAuthHandler(svc *auth.Service) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type registerReq struct {
	Phone             string `json:"phone" binding:"required"`
	Password          string `json:"password" binding:"required"`
	InviteCode        string `json:"invite_code"`
	DeviceFingerprint string `json:"device_fingerprint"`
}

type loginReq struct {
	Phone             string `json:"phone" binding:"required"`
	Password          string `json:"password" binding:"required"`
	DeviceFingerprint string `json:"device_fingerprint"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var r registerReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.Register(auth.RegisterInput{
		Phone:             r.Phone,
		Password:          r.Password,
		InviteCode:        r.InviteCode,
		DeviceFingerprint: r.DeviceFingerprint,
		IP:                c.ClientIP(),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id":    res.User.ID,
		"token":      res.Token,
		"expires_at": res.ExpiresAt,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var r loginReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.Login(auth.LoginInput{
		Phone:             r.Phone,
		Password:          r.Password,
		DeviceFingerprint: r.DeviceFingerprint,
		IP:                c.ClientIP(),
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id":    res.User.ID,
		"token":      res.Token,
		"expires_at": res.ExpiresAt,
	})
}
