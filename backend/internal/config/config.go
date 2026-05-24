package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config 集中管理所有运行时配置
type Config struct {
	AppEnv  string
	AppPort string

	// 数据库
	DBDriver             string
	DBDSN                string
	DBMaxIdleConns       int
	DBMaxOpenConns       int
	DBConnMaxLifetimeMin int
	DBConnMaxIdleMin     int

	// Redis
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	RedisPoolSize int
	RedisEnabled  bool

	// JWT
	JWTSecret      string
	JWTExpireHours int

	// 风控默认值（首次启动时写入数据库）
	RiskWinGoKillRate              float64
	RiskCoinTossBaseWinRate        float64
	RiskStreakThreshold            int
	RiskUserRecentWinRateThreshold float64
	RiskCircuitBreakerRatio        float64

	// 老带新返利倍率
	ReferralRateNormal   float64
	ReferralRateVIP      float64
	ReferralRatePlatinum float64

	// 默认管理员
	AdminPhone    string
	AdminPassword string
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func getEnvBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

// Load 从 .env 文件 + 环境变量加载配置
func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		AppEnv:  getEnv("APP_ENV", "dev"),
		AppPort: getEnv("APP_PORT", "8080"),

		DBDriver:             getEnv("DB_DRIVER", "sqlite"),
		DBDSN:                getEnv("DB_DSN", "./data/india.db"),
		DBMaxIdleConns:       getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBMaxOpenConns:       getEnvInt("DB_MAX_OPEN_CONNS", 100),
		DBConnMaxLifetimeMin: getEnvInt("DB_CONN_MAX_LIFETIME_MIN", 60),
		DBConnMaxIdleMin:     getEnvInt("DB_CONN_MAX_IDLE_MIN", 10),

		RedisAddr:     getEnv("REDIS_ADDR", ""),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),
		RedisPoolSize: getEnvInt("REDIS_POOL_SIZE", 50),
		RedisEnabled:  getEnvBool("REDIS_ENABLED", false),

		JWTSecret:      getEnv("JWT_SECRET", "dev-secret-change-me"),
		JWTExpireHours: getEnvInt("JWT_EXPIRE_HOURS", 72),

		RiskWinGoKillRate:              getEnvFloat("RISK_WIN_GO_KILL_RATE", 0.30),
		RiskCoinTossBaseWinRate:        getEnvFloat("RISK_COIN_TOSS_BASE_WIN_RATE", 0.48),
		RiskStreakThreshold:            getEnvInt("RISK_STREAK_THRESHOLD", 3),
		RiskUserRecentWinRateThreshold: getEnvFloat("RISK_USER_RECENT_WIN_RATE_THRESHOLD", 0.55),
		RiskCircuitBreakerRatio:        getEnvFloat("RISK_CIRCUIT_BREAKER_RATIO", 0.80),

		ReferralRateNormal:   getEnvFloat("REFERRAL_RATE_NORMAL", 0.05),
		ReferralRateVIP:      getEnvFloat("REFERRAL_RATE_VIP", 0.08),
		ReferralRatePlatinum: getEnvFloat("REFERRAL_RATE_PLATINUM", 0.12),

		AdminPhone:    getEnv("ADMIN_PHONE", "+910000000000"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),
	}
}
