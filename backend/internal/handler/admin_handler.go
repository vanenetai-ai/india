package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/india/betting/internal/model"
	"github.com/india/betting/internal/service/risk"
)

type AdminHandler struct {
	db   *gorm.DB
	risk *risk.Service
}

func NewAdminHandler(db *gorm.DB, riskSvc *risk.Service) *AdminHandler {
	return &AdminHandler{db: db, risk: riskSvc}
}

// =====================================================
// 仪表盘
// =====================================================
func (h *AdminHandler) Dashboard(c *gin.Context) {
	st, err := h.risk.Dashboard()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, st)
}

// =====================================================
// 风控配置
// =====================================================
func (h *AdminHandler) GetRiskConfig(c *gin.Context) {
	rc, err := h.risk.GetRiskConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rc)
}

func (h *AdminHandler) UpdateRiskConfig(c *gin.Context) {
	var rc model.RiskConfig
	if err := c.ShouldBindJSON(&rc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.risk.UpdateRiskConfig(rc)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

// =====================================================
// 用户列表 / 详情 / 关联
// =====================================================
type adminUserView struct {
	model.User
	TotalRecharge   float64 `json:"total_recharge"`
	TotalWithdraw   float64 `json:"total_withdraw"`
	NetProfit       float64 `json:"net_profit"`
	RecentWinCount  int64   `json:"recent_win_count"`
	RecentLoseCount int64   `json:"recent_lose_count"`
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	q := h.db.Model(&model.User{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("phone LIKE ? OR nickname LIKE ? OR invite_code LIKE ?", like, like, like)
	}
	var total int64
	q.Count(&total)
	var list []model.User
	q.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	views := make([]adminUserView, 0, len(list))
	for _, u := range list {
		v := adminUserView{User: u}
		h.db.Model(&model.RechargeOrder{}).Where("user_id = ? AND status = ?",
			u.ID, model.RechargeSuccess).
			Select("COALESCE(SUM(amount),0)").Row().Scan(&v.TotalRecharge)
		h.db.Model(&model.WithdrawOrder{}).Where("user_id = ? AND status IN ?",
			u.ID, []model.WithdrawStatus{model.WithdrawApproved, model.WithdrawPaid}).
			Select("COALESCE(SUM(amount),0)").Row().Scan(&v.TotalWithdraw)

		var betSum, payoutSum float64
		h.db.Model(&model.Bet{}).Where("user_id = ?", u.ID).
			Select("COALESCE(SUM(amount),0)").Row().Scan(&betSum)
		h.db.Model(&model.Bet{}).Where("user_id = ?", u.ID).
			Select("COALESCE(SUM(payout),0)").Row().Scan(&payoutSum)
		v.NetProfit = betSum - payoutSum

		h.db.Model(&model.Bet{}).Where("user_id = ? AND status = ?",
			u.ID, model.BetWin).Count(&v.RecentWinCount)
		h.db.Model(&model.Bet{}).Where("user_id = ? AND status = ?",
			u.ID, model.BetLose).Count(&v.RecentLoseCount)
		views = append(views, v)
	}
	c.JSON(http.StatusOK, gin.H{"users": views, "total": total})
}

func (h *AdminHandler) RelatedUsers(c *gin.Context) {
	uid := c.Param("id")
	list, err := h.risk.FindRelated(uid)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"related": list})
}

// =====================================================
// 点杀名单 / 冻结
// =====================================================
type pointKillReq struct {
	UserID string `json:"user_id" binding:"required"`
	Add    bool   `json:"add"`
	Reason string `json:"reason"`
}

func (h *AdminHandler) UpdatePointKill(c *gin.Context) {
	var r pointKillReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.risk.SetPointKill(r.UserID, r.Add); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type freezeReq struct {
	UserID string `json:"user_id" binding:"required"`
	Freeze bool   `json:"freeze"`
	Reason string `json:"reason"`
}

func (h *AdminHandler) ToggleFreeze(c *gin.Context) {
	var r freezeReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.risk.ToggleFreeze(r.UserID, r.Freeze); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// =====================================================
// 提现审核
// =====================================================
type approveWithdrawReq struct {
	OrderID string `json:"order_id" binding:"required"`
	Approve bool   `json:"approve"`
}

func (h *AdminHandler) ApproveWithdraw(c *gin.Context) {
	var r approveWithdrawReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var w model.WithdrawOrder
	if err := h.db.First(&w, "id = ?", r.OrderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	if w.Status != model.WithdrawPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order already processed"})
		return
	}
	if r.Approve {
		w.Status = model.WithdrawApproved
		h.db.Save(&w)
	} else {
		// 退款
		w.Status = model.WithdrawRejected
		h.db.Save(&w)
		h.db.Model(&model.User{}).Where("id = ?", w.UserID).
			Update("balance", gorm.Expr("balance + ?", w.Amount))
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "order": w})
}

// 充值订单分页
func (h *AdminHandler) ListRecharges(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var list []model.RechargeOrder
	var total int64
	h.db.Model(&model.RechargeOrder{}).Count(&total)
	h.db.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, gin.H{"orders": list, "total": total})
}

func (h *AdminHandler) ListWithdraws(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	q := h.db.Model(&model.WithdrawOrder{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var list []model.WithdrawOrder
	var total int64
	q.Count(&total)
	q.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, gin.H{"orders": list, "total": total})
}
