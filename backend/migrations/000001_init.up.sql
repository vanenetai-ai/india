-- =========================================================
-- India Betting Platform - Schema 000001 (initial)
-- 兼容 PostgreSQL 13+
-- =========================================================

CREATE TABLE IF NOT EXISTS users (
    id                 VARCHAR(36) PRIMARY KEY,
    phone              VARCHAR(32)  NOT NULL UNIQUE,
    password_hash      VARCHAR(128) NOT NULL,
    nickname           VARCHAR(64)  NOT NULL DEFAULT '',
    invite_code        VARCHAR(16)  NOT NULL UNIQUE,
    referrer_id        VARCHAR(36)  NOT NULL DEFAULT '',
    tier               INTEGER      NOT NULL DEFAULT 0,
    balance            DOUBLE PRECISION NOT NULL DEFAULT 0,
    frozen             BOOLEAN      NOT NULL DEFAULT FALSE,
    is_admin           BOOLEAN      NOT NULL DEFAULT FALSE,
    first_recharged    BOOLEAN      NOT NULL DEFAULT FALSE,
    in_point_kill_list BOOLEAN      NOT NULL DEFAULT FALSE,
    last_ip            VARCHAR(64)  NOT NULL DEFAULT '',
    last_device        VARCHAR(128) NOT NULL DEFAULT '',
    last_withdraw_addr VARCHAR(128) NOT NULL DEFAULT '',
    total_recharge     DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_withdraw     DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_bet          DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_payout       DOUBLE PRECISION NOT NULL DEFAULT 0,
    win_count          BIGINT       NOT NULL DEFAULT 0,
    lose_count         BIGINT       NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at         TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_users_referrer_id      ON users(referrer_id);
CREATE INDEX IF NOT EXISTS idx_users_tier             ON users(tier);
CREATE INDEX IF NOT EXISTS idx_users_frozen           ON users(frozen);
CREATE INDEX IF NOT EXISTS idx_users_is_admin         ON users(is_admin);
CREATE INDEX IF NOT EXISTS idx_users_first_recharged  ON users(first_recharged);
CREATE INDEX IF NOT EXISTS idx_users_in_point_kill    ON users(in_point_kill_list);
CREATE INDEX IF NOT EXISTS idx_users_last_ip          ON users(last_ip);
CREATE INDEX IF NOT EXISTS idx_users_last_device      ON users(last_device);
CREATE INDEX IF NOT EXISTS idx_users_last_withdraw    ON users(last_withdraw_addr);

CREATE TABLE IF NOT EXISTS login_logs (
    id          BIGSERIAL PRIMARY KEY,
    user_id     VARCHAR(36)  NOT NULL,
    ip          VARCHAR(64)  NOT NULL DEFAULT '',
    device      VARCHAR(128) NOT NULL DEFAULT '',
    user_agent  VARCHAR(256) NOT NULL DEFAULT '',
    success     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_login_logs_user    ON login_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_ip      ON login_logs(ip);
CREATE INDEX IF NOT EXISTS idx_login_logs_device  ON login_logs(device);
CREATE INDEX IF NOT EXISTS idx_login_logs_success ON login_logs(success);
CREATE INDEX IF NOT EXISTS idx_login_logs_created ON login_logs(created_at);

CREATE TABLE IF NOT EXISTS device_fingerprints (
    id           BIGSERIAL PRIMARY KEY,
    device       VARCHAR(128) NOT NULL DEFAULT '',
    ip           VARCHAR(64)  NOT NULL DEFAULT '',
    user_id      VARCHAR(36)  NOT NULL DEFAULT '',
    hit_count    INTEGER      NOT NULL DEFAULT 1,
    last_seen_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_dev_fp_device_ip ON device_fingerprints(device, ip);
CREATE INDEX IF NOT EXISTS idx_dev_fp_user      ON device_fingerprints(user_id);
CREATE INDEX IF NOT EXISTS idx_dev_fp_last_seen ON device_fingerprints(last_seen_at);

CREATE TABLE IF NOT EXISTS game_issues (
    id           VARCHAR(36) PRIMARY KEY,
    kind         VARCHAR(16)  NOT NULL,
    issue_no     VARCHAR(32)  NOT NULL UNIQUE,
    open_at      TIMESTAMPTZ  NOT NULL,
    close_at     TIMESTAMPTZ  NOT NULL,
    draw_at      TIMESTAMPTZ  NOT NULL,
    result_json  TEXT         NOT NULL DEFAULT '',
    closed       BOOLEAN      NOT NULL DEFAULT FALSE,
    total_in     DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_out    DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_issues_kind_drawn ON game_issues(kind, draw_at);
CREATE INDEX IF NOT EXISTS idx_issues_closed     ON game_issues(closed);

CREATE TABLE IF NOT EXISTS bets (
    id          VARCHAR(36) PRIMARY KEY,
    user_id     VARCHAR(36)  NOT NULL,
    kind        VARCHAR(16)  NOT NULL,
    issue_no    VARCHAR(32)  NOT NULL,
    option_str  VARCHAR(32)  NOT NULL DEFAULT '',
    number      INTEGER      NOT NULL DEFAULT -1,
    amount      DOUBLE PRECISION NOT NULL DEFAULT 0,
    status      INTEGER      NOT NULL DEFAULT 0,
    payout      DOUBLE PRECISION NOT NULL DEFAULT 0,
    ip          VARCHAR(64)  NOT NULL DEFAULT '',
    device      VARCHAR(128) NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    settled_at  TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_bets_user    ON bets(user_id);
CREATE INDEX IF NOT EXISTS idx_bets_kind    ON bets(kind);
CREATE INDEX IF NOT EXISTS idx_bets_issue   ON bets(issue_no);
CREATE INDEX IF NOT EXISTS idx_bets_status  ON bets(status);
CREATE INDEX IF NOT EXISTS idx_bets_ip      ON bets(ip);
CREATE INDEX IF NOT EXISTS idx_bets_device  ON bets(device);
CREATE INDEX IF NOT EXISTS idx_bets_created ON bets(created_at);

CREATE TABLE IF NOT EXISTS recharge_orders (
    id          VARCHAR(36) PRIMARY KEY,
    user_id     VARCHAR(36)  NOT NULL,
    amount      DOUBLE PRECISION NOT NULL DEFAULT 0,
    channel     VARCHAR(16)  NOT NULL DEFAULT '',
    status      INTEGER      NOT NULL DEFAULT 0,
    tx_hash     VARCHAR(128) NOT NULL DEFAULT '',
    ip          VARCHAR(64)  NOT NULL DEFAULT '',
    device      VARCHAR(128) NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_recharge_user    ON recharge_orders(user_id);
CREATE INDEX IF NOT EXISTS idx_recharge_status  ON recharge_orders(status);
CREATE INDEX IF NOT EXISTS idx_recharge_channel ON recharge_orders(channel);
CREATE INDEX IF NOT EXISTS idx_recharge_tx      ON recharge_orders(tx_hash);
CREATE INDEX IF NOT EXISTS idx_recharge_created ON recharge_orders(created_at);

CREATE TABLE IF NOT EXISTS withdraw_orders (
    id          VARCHAR(36) PRIMARY KEY,
    user_id     VARCHAR(36)  NOT NULL,
    amount      DOUBLE PRECISION NOT NULL DEFAULT 0,
    address     VARCHAR(128) NOT NULL DEFAULT '',
    status      INTEGER      NOT NULL DEFAULT 0,
    reason      VARCHAR(256) NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_withdraw_user    ON withdraw_orders(user_id);
CREATE INDEX IF NOT EXISTS idx_withdraw_status  ON withdraw_orders(status);
CREATE INDEX IF NOT EXISTS idx_withdraw_address ON withdraw_orders(address);
CREATE INDEX IF NOT EXISTS idx_withdraw_created ON withdraw_orders(created_at);

CREATE TABLE IF NOT EXISTS referral_rewards (
    id              VARCHAR(36) PRIMARY KEY,
    referrer_id     VARCHAR(36)  NOT NULL,
    referee_id      VARCHAR(36)  NOT NULL,
    recharge_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
    reward_rate     DOUBLE PRECISION NOT NULL DEFAULT 0,
    reward_amount   DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ref_rewards_referrer ON referral_rewards(referrer_id);
CREATE INDEX IF NOT EXISTS idx_ref_rewards_referee  ON referral_rewards(referee_id);
CREATE INDEX IF NOT EXISTS idx_ref_rewards_created  ON referral_rewards(created_at);

CREATE TABLE IF NOT EXISTS risk_configs (
    id                              SERIAL PRIMARY KEY,
    win_go_kill_rate                DOUBLE PRECISION NOT NULL DEFAULT 0.30,
    coin_toss_base_win_rate         DOUBLE PRECISION NOT NULL DEFAULT 0.48,
    streak_penalty_threshold        INTEGER          NOT NULL DEFAULT 3,
    user_recent_win_rate_threshold  DOUBLE PRECISION NOT NULL DEFAULT 0.55,
    circuit_breaker_ratio           DOUBLE PRECISION NOT NULL DEFAULT 0.80,
    circuit_breaker_active          BOOLEAN          NOT NULL DEFAULT FALSE,
    updated_at                      TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS risk_alerts (
    id         BIGSERIAL PRIMARY KEY,
    kind       VARCHAR(32)  NOT NULL,
    severity   VARCHAR(16)  NOT NULL DEFAULT 'info',
    user_id    VARCHAR(36)  NOT NULL DEFAULT '',
    detail     TEXT         NOT NULL DEFAULT '',
    resolved   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_alerts_kind      ON risk_alerts(kind);
CREATE INDEX IF NOT EXISTS idx_alerts_severity  ON risk_alerts(severity);
CREATE INDEX IF NOT EXISTS idx_alerts_user      ON risk_alerts(user_id);
CREATE INDEX IF NOT EXISTS idx_alerts_resolved  ON risk_alerts(resolved);
CREATE INDEX IF NOT EXISTS idx_alerts_created   ON risk_alerts(created_at);

CREATE TABLE IF NOT EXISTS point_kill_entries (
    id          BIGSERIAL PRIMARY KEY,
    user_id     VARCHAR(36)  NOT NULL UNIQUE,
    reason      VARCHAR(256) NOT NULL DEFAULT '',
    operator_id VARCHAR(36)  NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS daily_finance_summaries (
    id             BIGSERIAL PRIMARY KEY,
    date           VARCHAR(10)  NOT NULL UNIQUE,
    total_recharge DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_withdraw DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_bet      DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_payout   DOUBLE PRECISION NOT NULL DEFAULT 0,
    net_profit     DOUBLE PRECISION NOT NULL DEFAULT 0,
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id         BIGSERIAL PRIMARY KEY,
    admin_id   VARCHAR(36)  NOT NULL DEFAULT '',
    action     VARCHAR(64)  NOT NULL DEFAULT '',
    target     VARCHAR(128) NOT NULL DEFAULT '',
    detail     TEXT         NOT NULL DEFAULT '',
    ip         VARCHAR(64)  NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_audit_admin   ON audit_logs(admin_id);
CREATE INDEX IF NOT EXISTS idx_audit_action  ON audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_logs(created_at);

-- 默认风控配置
INSERT INTO risk_configs (
    win_go_kill_rate, coin_toss_base_win_rate, streak_penalty_threshold,
    user_recent_win_rate_threshold, circuit_breaker_ratio, circuit_breaker_active, updated_at
)
SELECT 0.30, 0.48, 3, 0.55, 0.80, FALSE, NOW()
WHERE NOT EXISTS (SELECT 1 FROM risk_configs);
