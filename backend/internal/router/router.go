package router

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/india/betting/internal/cache"
	"github.com/india/betting/internal/config"
	"github.com/india/betting/internal/handler"
	"github.com/india/betting/internal/middleware"
)

// Deps 集中传递依赖
type Deps struct {
	Cfg      *config.Config
	Cache    cache.Cache
	DB       *gorm.DB
	Auth     *handler.AuthHandler
	User     *handler.UserHandler
	Game     *handler.GameHandler
	Recharge *handler.RechargeHandler
	Admin    *handler.AdminHandler
}

// New 注册所有路由
func New(d Deps) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type", "X-Device"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	// ----------- 健康检查 -----------
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true, "ts": time.Now().Unix()})
	})
	r.GET("/health/db", func(c *gin.Context) {
		sqlDB, err := d.DB.DB()
		if err != nil {
			c.JSON(500, gin.H{"ok": false, "err": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			c.JSON(500, gin.H{"ok": false, "err": err.Error()})
			return
		}
		stats := sqlDB.Stats()
		c.JSON(200, gin.H{
			"ok":            true,
			"open":          stats.OpenConnections,
			"in_use":        stats.InUse,
			"idle":          stats.Idle,
			"wait_count":    stats.WaitCount,
			"wait_duration": stats.WaitDuration.String(),
		})
	})
	r.GET("/health/cache", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := d.Cache.Ping(ctx); err != nil {
			c.JSON(500, gin.H{"ok": false, "err": err.Error()})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// ----------- 需求参考图片（挂载到容器 /data/photos） -----------
	const photoDir = "/data/photos"
	if fi, err := os.Stat(photoDir); err == nil && fi.IsDir() {
		r.Static("/photo", photoDir)
	}

	api := r.Group("/api/v1")

	// 公开列表：用于客户端/管理端展示需求参考截图列表
	api.GET("/photos", func(c *gin.Context) {
		entries, err := os.ReadDir(photoDir)
		if err != nil {
			c.JSON(200, gin.H{"items": []any{}})
			return
		}
		items := make([]gin.H, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			lower := strings.ToLower(name)
			if !(strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") ||
				strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".webp") || strings.HasSuffix(lower, ".gif")) {
				continue
			}
			info, _ := e.Info()
			items = append(items, gin.H{
				"name": name,
				"size": info.Size(),
				"url":  "/photo/" + filepath.ToSlash(name),
			})
		}
		sort.Slice(items, func(i, j int) bool { return items[i]["name"].(string) < items[j]["name"].(string) })
		c.JSON(200, gin.H{"items": items})
	})

	// ----------------- 公共 -----------------
	auth := api.Group("/auth")
	{
		auth.POST("/register", d.Auth.Register)
		auth.POST("/login", d.Auth.Login)
	}

	// ----------------- 客户端（需登录） -----------------
	authed := api.Group("/")
	authed.Use(middleware.AuthRequired(d.Cfg.JWTSecret))
	{
		// user
		authed.GET("/me", d.User.Profile)
		authed.PUT("/me", d.User.UpdateProfile)

		// games
		authed.GET("/games/win_go/current", d.Game.CurrentWinGoIssue)
		authed.POST("/games/win_go/bet", d.Game.PlaceWinGoBet)
		authed.GET("/games/win_go/history", d.Game.WinGoHistory)

		authed.GET("/games/coin_toss/current", d.Game.CurrentCoinTossIssue)
		authed.POST("/games/coin_toss/bet", d.Game.PlaceCoinTossBet)
		authed.GET("/games/coin_toss/history", d.Game.CoinTossHistory)

		authed.GET("/games/my_bets", d.Game.MyBets)

		// recharge / withdraw / referral
		authed.POST("/recharge", d.Recharge.CreateRecharge)
		authed.POST("/withdraw", d.Recharge.CreateWithdraw)
		authed.GET("/referral/rewards", d.Recharge.ReferralRewards)
	}

	// ----------------- 管理端（需管理员） -----------------
	admin := api.Group("/admin")
	admin.Use(middleware.AuthRequired(d.Cfg.JWTSecret), middleware.AdminRequired())
	{
		admin.GET("/dashboard", d.Admin.Dashboard)

		admin.GET("/risk/config", d.Admin.GetRiskConfig)
		admin.PUT("/risk/config", d.Admin.UpdateRiskConfig)

		admin.GET("/users", d.Admin.ListUsers)
		admin.GET("/users/:id/related", d.Admin.RelatedUsers)
		admin.POST("/users/point_kill", d.Admin.UpdatePointKill)
		admin.POST("/users/freeze", d.Admin.ToggleFreeze)

		admin.GET("/recharges", d.Admin.ListRecharges)
		admin.GET("/withdraws", d.Admin.ListWithdraws)
		admin.POST("/withdraws/approve", d.Admin.ApproveWithdraw)
	}

	return r
}
