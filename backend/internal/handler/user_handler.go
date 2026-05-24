package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/india/betting/internal/middleware"
	"github.com/india/betting/internal/model"
)

type UserHandler struct {
	db *gorm.DB
}

func NewUserHandler(db *gorm.DB) *UserHandler { return &UserHandler{db: db} }

func (h *UserHandler) Profile(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var u model.User
	if err := h.db.First(&u, "id = ?", uid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, u)
}

type updateProfileReq struct {
	Nickname string `json:"nickname"`
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var r updateProfileReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if r.Nickname != "" {
		h.db.Model(&model.User{}).Where("id = ?", uid).Update("nickname", r.Nickname)
	}
	var u model.User
	h.db.First(&u, "id = ?", uid)
	c.JSON(http.StatusOK, u)
}
