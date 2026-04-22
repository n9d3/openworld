# openworld-server

Go backend scaffold for an open-world survival crafting game.

## 目標

這個專案是給 **開放世界 / 生存工藝 / 多玩家互動** 遊戲後端的實戰骨架，先以 **Phase 0 地基** 為目標：

- API server 可啟動
- Gateway server 可啟動
- Worker 可啟動
- PostgreSQL / Redis 可連線
- migration 可跑
- `/healthz` 可回應
- 基本 error model / config / logger / docker-compose 都準備好

目前這版先完成 **Phase 0 scaffold**，後續往下接：

1. Auth / Player
2. Inventory / Item
3. Crafting
4. Resource Gathering
5. Building
6. WebSocket Realtime Sync

---

## 專案結構

```bash
openworld-server/
├── cmd/
│   ├── api/
│   ├── gateway/
│   ├── worker/
│   └── migrate/
├── configs/
├── deployments/docker/
├── migrations/postgres/
├── internal/
│   ├── app/
│   ├── bootstrap/
│   ├── delivery/
│   ├── infrastructure/
│   └── shared/
├── assets/
├── docs/
├── scripts/
└── test/
```

---

## Phase 0 範圍

### 1. Bootstrap
- config loader
- logger
- postgres init
- redis init
- health check

### 2. Runtime
- API app
- Gateway app
- Worker app

### 3. Infra
- docker-compose local
- postgres migration
- Makefile

### 4. Common
- app error model
- JSON response format
- middleware placeholders

---

## 技術選型

- Go 1.24
- Echo
- PostgreSQL
- Redis
- sqlx
- gorilla/websocket
- zerolog
- yaml config
- golang-migrate

---

## Local 開發

### 1. 啟 infra

```bash
make infra-up
```

### 2. 跑 migration

```bash
make migrate-up
```

### 3. 啟 API

```bash
make run-api
```

### 4. 啟 Gateway

```bash
make run-gateway
```

### 5. 啟 Worker

```bash
make run-worker
```

---

## Health Check

### API
- `GET http://localhost:8080/healthz`

### Gateway
- `GET http://localhost:8081/healthz`

### Worker
- log startup only

---

## Config

主要設定檔：

- `configs/config.local.yaml`

可以透過環境變數覆蓋：

- `APP_CONFIG_PATH`

---

## Make 指令

```bash
make infra-up
make infra-down
make migrate-up
make migrate-down
make run-api
make run-gateway
make run-worker
make test
```

---

## Phase 1 之後的開發順序

建議照下面順序往下接：

1. Auth / Session
2. Player Profile
3. Inventory / Item Definition
4. Crafting
5. World Resource
6. Building
7. WebSocket Realtime
8. Worker Jobs / Cleanup / Stability

---

## Phase 0 完成標準

- [ ] API server 可啟動
- [ ] Gateway server 可啟動
- [ ] Worker 可啟動
- [ ] PostgreSQL 可連
- [ ] Redis 可連
- [ ] migration 可跑
- [ ] `/healthz` 可回應
- [ ] 統一 logger / config / error model 已建立

