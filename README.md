# India Betting Platform (Full-Stack Skeleton)

一个面向印度市场的博彩集成平台脚手架。包含：

- **Backend**：Go + Gin + GORM + JWT，提供用户认证、Win Go / Coin Toss 概率引擎、充值老带新返利、关联用户查询、管理端风控接口。
- **Frontend Client (Flutter)**：客户端 App，跨手机 / 桌面，包含登录、首页、Win Go、Coin Toss、充值。
- **Frontend Admin (Flutter)**：管理端，跨手机 / 桌面，包含仪表盘、风控面板（杀率滑块）、用户管理、关联账号检测、充值审核。
- **Proto**：前后端共享的数据定义（`proto/`）。

## 目录结构

```
india/
├── proto/                       # 共享 protobuf 定义
│   ├── auth.proto
│   ├── user.proto
│   ├── game.proto
│   ├── recharge.proto
│   └── admin.proto
├── backend/                     # Go Gin 后端
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── middleware/
│   │   ├── model/
│   │   ├── handler/
│   │   ├── service/
│   │   │   ├── auth/
│   │   │   ├── game/            # Win Go / Coin Toss 引擎
│   │   │   ├── recharge/        # 老带新倍率返利
│   │   │   └── risk/            # 关联账号 / 熔断
│   │   └── router/
│   ├── go.mod
│   ├── Dockerfile
│   └── .env.example
├── frontend_client/             # Flutter 客户端
├── frontend_admin/              # Flutter 管理端
├── docker-compose.yml
└── README.md
```

## 核心业务逻辑

### Win Go（红绿 / 大小双色）

数字 0-9，每期开一个。后台每期结算前在 4 秒窗口执行**赔付矩阵筛选**：

1. **Hard Kill**：过滤使平台亏损的数字。
2. **Point Kill**：命中点杀名单的 UID 押注的数字直接剔除。
3. **Smooth Selection**：在剩余"安全数字"中选择不形成明显长龙的数字。
4. **防漏算补丁**：若 10 个数字全亏损，强制选择 `max(ProfitArray)`。

### Coin Toss（抛硬币）

1. **Fixed Bet Tiers**：仅允许 `1, 5, 10, 20, 100, 500, 1000` 档位，单期最多连投 4 期。
2. **Probability Smoothing**：连胜惩戒因子，单账户连赢 3 局后下一局胜率自动下调（阈值默认 48%）。
3. **对冲检测**：禁止多账号同期同金额对买正/反，多次触发自动判定同一人。

### 后台风控面板

- `Win Go 杀率阈值`：1%-95%，强制每期开出的数字为平台贡献不低于此比例净利润。
- `Coin Toss 基础胜率`：45%-49%，控制整体放水程度。
- `BaseWinRate`：单用户近期胜率超阈值时自动 -10%。
- `熔断警报`：当日总出金超入金 80% 时自动锁死至最严苛参数。

### 充值老带新返利

- 推荐用户首充触发**返利倍率**（普通 5% / VIP 8% / 白金 12%）。
- 关联用户查询：基于 `设备指纹 + IP + 提现地址 + 对冲行为` 四维交叉判定。

## 启动

```bash
# 一键启动后端 + Postgres + Redis
docker compose up --build

# Flutter 客户端 / 管理端
cd frontend_client && flutter run
cd frontend_admin  && flutter run -d windows
```
