package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/india/betting/internal/cache"
	"github.com/india/betting/internal/config"
	"github.com/india/betting/internal/database"
	"github.com/india/betting/internal/handler"
	"github.com/india/betting/internal/model"
	"github.com/india/betting/internal/router"
	authsvc "github.com/india/betting/internal/service/auth"
	gamesvc "github.com/india/betting/internal/service/game"
	rechargesvc "github.com/india/betting/internal/service/recharge"
	risksvc "github.com/india/betting/internal/service/risk"
)

func main() {
	cfg := config.Load()

	// DB
	db, err := database.Init(cfg)
	if err != nil {
		log.Fatalf("init db: %v", err)
	}

	// Cache (Redis 可选，未启用时退化为 NopCache)
	cc := cache.NewFromConfig(cfg)
	defer func() { _ = cc.Close() }()

	// Services
	auth := authsvc.NewService(db, cfg)
	winGo := gamesvc.NewWinGoEngine(db)
	coinToss := gamesvc.NewCoinTossEngine(db)
	recharge := rechargesvc.NewService(db, cfg)
	risk := risksvc.NewService(db)

	// 后台调度器：每分钟自动开奖
	sched := gamesvc.NewScheduler(db, winGo, coinToss, func() (*model.RiskConfig, error) {
		return risk.GetRiskConfig()
	})
	sched.Start()
	defer sched.Stop()

	// Handlers
	authH := handler.NewAuthHandler(auth)
	userH := handler.NewUserHandler(db)
	gameH := handler.NewGameHandler(db, winGo, coinToss)
	rechargeH := handler.NewRechargeHandler(recharge)
	adminH := handler.NewAdminHandler(db, risk)

	r := router.New(router.Deps{
		Cfg:      cfg,
		Cache:    cc,
		DB:       db,
		Auth:     authH,
		User:     userH,
		Game:     gameH,
		Recharge: rechargeH,
		Admin:    adminH,
	})

	addr := ":" + cfg.AppPort
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 优雅启停
	go func() {
		log.Printf("[server] listening on %s env=%s db=%s", addr, cfg.AppEnv, cfg.DBDriver)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[server] shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Println("[server] bye")
}
