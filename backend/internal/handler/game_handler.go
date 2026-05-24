package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/india/betting/internal/middleware"
	"github.com/india/betting/internal/model"
	"github.com/india/betting/internal/service/game"
)

type GameHandler struct {
	db       *gorm.DB
	winGo    *game.WinGoEngine
	coinToss *game.CoinTossEngine
}

func NewGameHandler(db *gorm.DB, wg *game.WinGoEngine, ct *game.CoinTossEngine) *GameHandler {
	return &GameHandler{db: db, winGo: wg, coinToss: ct}
}

// =====================================================
// 当前期次
// =====================================================
func (h *GameHandler) CurrentWinGoIssue(c *gin.Context) {
	iss, err := h.winGo.EnsureIssue(time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, iss)
}

func (h *GameHandler) CurrentCoinTossIssue(c *gin.Context) {
	iss, err := h.coinToss.EnsureIssue(time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, iss)
}

// =====================================================
// Win Go 下注 / 历史
// =====================================================
type winGoBetReq struct {
	IssueNo string  `json:"issue_no" binding:"required"`
	Option  string  `json:"option"   binding:"required"`
	Number  int     `json:"number"`
	Amount  float64 `json:"amount"   binding:"required"`
}

func (h *GameHandler) PlaceWinGoBet(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var r winGoBetReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bet, err := h.winGo.PlaceBet(game.PlaceBetInput{
		UserID: uid, IssueNo: r.IssueNo, Option: r.Option, Number: r.Number,
		Amount: r.Amount, IP: c.ClientIP(), Device: c.GetHeader("X-Device"),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bet)
}

func (h *GameHandler) WinGoHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var list []model.GameIssue
	var total int64
	q := h.db.Model(&model.GameIssue{}).Where("kind = ? AND closed = ?", model.GameWinGo, true)
	q.Count(&total)
	q.Order("draw_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	type resultRow struct {
		IssueNo      string `json:"issue_no"`
		ResultNumber int    `json:"result_number"`
		Color        string `json:"color"`
		Size         string `json:"size"`
		DrawAt       int64  `json:"draw_at"`
	}
	rows := make([]resultRow, 0, len(list))
	for _, x := range list {
		var r game.WinGoResult
		_ = json.Unmarshal([]byte(x.ResultJSON), &r)
		rows = append(rows, resultRow{
			IssueNo: x.IssueNo, ResultNumber: r.Number, Color: r.Color, Size: r.Size,
			DrawAt: x.DrawAt.Unix(),
		})
	}
	c.JSON(http.StatusOK, gin.H{"results": rows, "total": total})
}

// =====================================================
// Coin Toss 下注 / 历史
// =====================================================
type coinTossBetReq struct {
	IssueNo string  `json:"issue_no" binding:"required"`
	Side    string  `json:"side"     binding:"required"`
	Amount  float64 `json:"amount"   binding:"required"`
}

func (h *GameHandler) PlaceCoinTossBet(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var r coinTossBetReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bet, err := h.coinToss.PlaceBet(game.CoinPlaceBetInput{
		UserID: uid, IssueNo: r.IssueNo, Side: r.Side, Amount: r.Amount,
		IP: c.ClientIP(), Device: c.GetHeader("X-Device"),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bet)
}

func (h *GameHandler) CoinTossHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var list []model.GameIssue
	var total int64
	q := h.db.Model(&model.GameIssue{}).Where("kind = ? AND closed = ?", model.GameCoinToss, true)
	q.Count(&total)
	q.Order("draw_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	type resultRow struct {
		IssueNo string `json:"issue_no"`
		Side    string `json:"side"`
		DrawAt  int64  `json:"draw_at"`
	}
	rows := make([]resultRow, 0, len(list))
	for _, x := range list {
		var r game.CoinTossResult
		_ = json.Unmarshal([]byte(x.ResultJSON), &r)
		rows = append(rows, resultRow{IssueNo: x.IssueNo, Side: r.Side, DrawAt: x.DrawAt.Unix()})
	}
	c.JSON(http.StatusOK, gin.H{"results": rows, "total": total})
}

// MyBets 我的下注（混合两个游戏）
func (h *GameHandler) MyBets(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	kind := c.Query("kind")
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var list []model.Bet
	var total int64
	q := h.db.Model(&model.Bet{}).Where("user_id = ?", uid)
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	q.Count(&total)
	q.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, gin.H{"bets": list, "total": total})
}
