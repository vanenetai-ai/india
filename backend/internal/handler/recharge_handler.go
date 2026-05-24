package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/india/betting/internal/middleware"
	"github.com/india/betting/internal/service/recharge"
)

type RechargeHandler struct {
	svc *recharge.Service
}

func NewRechargeHandler(svc *recharge.Service) *RechargeHandler {
	return &RechargeHandler{svc: svc}
}

type rechargeReq struct {
	Amount  float64 `json:"amount" binding:"required"`
	Channel string  `json:"channel"`
}

func (h *RechargeHandler) CreateRecharge(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var r rechargeReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if r.Channel == "" {
		r.Channel = "demo"
	}
	order, err := h.svc.CreateRecharge(uid, r.Amount, r.Channel)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order, "pay_url": ""})
}

type withdrawReq struct {
	Amount  float64 `json:"amount"  binding:"required"`
	Address string  `json:"address" binding:"required"`
}

func (h *RechargeHandler) CreateWithdraw(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var r withdrawReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order, err := h.svc.CreateWithdraw(uid, r.Amount, r.Address)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order})
}

func (h *RechargeHandler) ReferralRewards(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	rewards, total, sum, err := h.svc.ListReferralRewards(uid, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"rewards":      rewards,
		"total_count":  total,
		"total_amount": sum,
	})
}
