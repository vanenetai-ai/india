package database

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/india/betting/internal/config"
	"github.com/india/betting/internal/model"
)

// 内嵌 SQL 迁移文件（便于容器内不依赖外部目录）
//
//go:embed migrations/*.sql
var migrationFS embed.FS

// Init 初始化数据库连接，先 ping 重试，再执行 SQL 迁移 + GORM AutoMigrate，最后写种子
func Init(cfg *config.Config) (*gorm.DB, error) {
	db, err := openDB(cfg)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := configurePool(db, cfg); err != nil {
		return nil, fmt.Errorf("configure pool: %w", err)
	}

	if err := pingWithRetry(db, 30, time.Second); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	// 1) 表结构：postgres 走 SQL migrations；sqlite 走 GORM AutoMigrate
	driver := strings.ToLower(cfg.DBDriver)
	if driver == "postgres" || driver == "pg" || driver == "psql" {
		if err := runSQLMigrations(db); err != nil {
			return nil, fmt.Errorf("sql migrations: %w", err)
		}
	} else {
		if err := db.AutoMigrate(model.AllModels()...); err != nil {
			return nil, fmt.Errorf("auto migrate: %w", err)
		}
	}

	// 3) 种子数据
	if err := seed(db, cfg); err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}

	log.Printf("[db] connected driver=%s ready", cfg.DBDriver)
	return db, nil
}

// openDB 根据驱动打开连接
func openDB(cfg *config.Config) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		Logger:                                   gormlogger.Default.LogMode(gormlogger.Warn),
		PrepareStmt:                              true,
		DisableForeignKeyConstraintWhenMigrating: true,
	}

	switch strings.ToLower(cfg.DBDriver) {
	case "postgres", "pg", "psql":
		return gorm.Open(postgres.Open(cfg.DBDSN), gormCfg)
	case "sqlite", "sqlite3", "":
		// 确保 sqlite 文件目录存在
		if dir := filepath.Dir(cfg.DBDSN); dir != "" {
			_ = os.MkdirAll(dir, 0o755)
		}
		return gorm.Open(sqlite.Open(cfg.DBDSN), gormCfg)
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER=%s", cfg.DBDriver)
	}
}

// configurePool 配置连接池
func configurePool(db *gorm.DB, cfg *config.Config) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetimeMin) * time.Minute)
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.DBConnMaxIdleMin) * time.Minute)
	return nil
}

// pingWithRetry 启动时 Postgres 容器可能未 ready，重试若干次
func pingWithRetry(db *gorm.DB, attempts int, interval time.Duration) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	var lastErr error
	for i := 1; i <= attempts; i++ {
		if err := sqlDB.Ping(); err == nil {
			return nil
		} else {
			lastErr = err
			log.Printf("[db] ping attempt %d/%d failed: %v", i, attempts, err)
			time.Sleep(interval)
		}
	}
	return lastErr
}

// runSQLMigrations 顺序应用 migrations/*.up.sql；用 schema_migrations 表记录已执行
func runSQLMigrations(db *gorm.DB) error {
	if err := db.Exec(`
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version VARCHAR(64) PRIMARY KEY,
            applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
        )`).Error; err != nil {
		return err
	}

	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return err
	}

	type item struct {
		version string
		name    string
	}
	files := make([]item, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		// 文件名形如 000001_init.up.sql，version 取 "000001_init"
		version := strings.TrimSuffix(name, ".up.sql")
		files = append(files, item{version: version, name: name})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].version < files[j].version })

	for _, f := range files {
		var n int64
		if err := db.Raw("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", f.version).Scan(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		buf, err := migrationFS.ReadFile(filepath.ToSlash("migrations/" + f.name))
		if err != nil {
			return err
		}
		log.Printf("[db] applying migration %s", f.version)
		// pgx 在 prepared 模式下不接受一次发送多条语句，按 ; 拆分逐条执行
		stmts := splitSQL(string(buf))
		for idx, stmt := range stmts {
			s := strings.TrimSpace(stmt)
			if s == "" {
				continue
			}
			if err := db.Exec(s).Error; err != nil {
				return fmt.Errorf("apply %s stmt#%d: %w", f.version, idx, err)
			}
		}
		if err := db.Exec("INSERT INTO schema_migrations(version) VALUES(?)", f.version).Error; err != nil {
			return err
		}
	}
	return nil
}

// splitSQL 把多语句 SQL 拆分为单语句切片
//   - 跳过 -- 行注释 与 /* ... */ 块注释
//   - 正确处理单引号字符串中的分号（用 '' 转义）
func splitSQL(s string) []string {
	var out []string
	var buf strings.Builder
	inSingle := false
	inLineComment := false
	inBlockComment := false
	i := 0
	for i < len(s) {
		c := s[i]
		// 块注释结束
		if inBlockComment {
			if c == '*' && i+1 < len(s) && s[i+1] == '/' {
				inBlockComment = false
				i += 2
				continue
			}
			i++
			continue
		}
		// 行注释结束
		if inLineComment {
			if c == '\n' {
				inLineComment = false
				buf.WriteByte(c)
			}
			i++
			continue
		}
		// 不在串中：识别注释开头
		if !inSingle {
			if c == '-' && i+1 < len(s) && s[i+1] == '-' {
				inLineComment = true
				i += 2
				continue
			}
			if c == '/' && i+1 < len(s) && s[i+1] == '*' {
				inBlockComment = true
				i += 2
				continue
			}
		}
		// 串边界
		if c == '\'' {
			// '' 转义
			if inSingle && i+1 < len(s) && s[i+1] == '\'' {
				buf.WriteByte(c)
				buf.WriteByte(c)
				i += 2
				continue
			}
			inSingle = !inSingle
			buf.WriteByte(c)
			i++
			continue
		}
		// 分号切分
		if c == ';' && !inSingle {
			out = append(out, buf.String())
			buf.Reset()
			i++
			continue
		}
		buf.WriteByte(c)
		i++
	}
	if strings.TrimSpace(buf.String()) != "" {
		out = append(out, buf.String())
	}
	return out
}

// seed 种子数据：默认风控配置 + 默认管理员
func seed(db *gorm.DB, cfg *config.Config) error {
	// 1) 风控配置（SQL 迁移已写入 default 行；这里仅 sqlite 路径补齐）
	var rc model.RiskConfig
	if err := db.First(&rc).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		rc = model.RiskConfig{
			WinGoKillRate:              cfg.RiskWinGoKillRate,
			CoinTossBaseWinRate:        cfg.RiskCoinTossBaseWinRate,
			StreakPenaltyThreshold:     cfg.RiskStreakThreshold,
			UserRecentWinRateThreshold: cfg.RiskUserRecentWinRateThreshold,
			CircuitBreakerRatio:        cfg.RiskCircuitBreakerRatio,
			CircuitBreakerActive:       false,
			UpdatedAt:                  time.Now(),
		}
		if err := db.Create(&rc).Error; err != nil {
			return err
		}
		log.Println("[db] seeded default RiskConfig")
	}

	// 2) 默认管理员
	var admin model.User
	if err := db.Where("phone = ?", cfg.AdminPhone).First(&admin).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
		admin = model.User{
			ID:           uuid.NewString(),
			Phone:        cfg.AdminPhone,
			PasswordHash: string(hash),
			Nickname:     "Root",
			InviteCode:   "ADMIN000",
			IsAdmin:      true,
			Tier:         model.TierPlatinum,
		}
		if err := db.Create(&admin).Error; err != nil {
			return err
		}
		log.Printf("[db] seeded default admin phone=%s pwd=%s", cfg.AdminPhone, cfg.AdminPassword)
	}

	return nil
}
