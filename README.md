# openworld-server

Go backend for a **real-time multiplayer open-world survival game**.

---

## 🎯 目前進度（MVP Core 完成）

目前專案已完成 **基礎可玩的多人遊戲核心**：

### ✅ 已完成

- Auth（JWT）
- Player 建立 / 查詢
- SQLite 本地持久化（適用 dedicated server）
- WebSocket 即時連線
- Player State（記憶體世界狀態）
- Server Authoritative Movement（伺服器控制移動）
- Tick Loop（固定時間更新）
- World（地形高度系統入口）
- Position Persistence（定期寫回 DB）
- 多玩家同步（broadcast）

👉 已具備 **Dedicated Server 模式遊戲後端雛形**

---

## 🧠 核心設計理念

Client → Input（方向）  
Server → 計算位置（權威）  
Server → 廣播結果

---

## 🧱 專案結構

```bash
openworld-server/
├── cmd/
│   └── server/
├── configs/
├── internal/
│   ├── app/
│   ├── bootstrap/
│   ├── delivery/
│   │   ├── http/
│   │   └── websocket/
│   ├── domain/
│   │   ├── player/
│   │   └── world/
│   ├── infrastructure/
│   │   ├── persistence/sqlstore/
│   │   └── security/
│   └── usecase/
├── saves/
```
---

## 🚀 運行方式

```bash
go run ./cmd/server
```

---

## 🔐 API

POST /api/v1/auth/login  
POST /api/v1/players  
GET  /api/v1/players/me

---

## 🌐 WebSocket

ws://localhost:8080/ws?token=<accessToken>

### 傳送

```json
{"type":"player.input","data":{"dx":1,"dz":0}}
```

### 接收

```json
{
  "type": "player.moved",
  "data": {
    "playerId": "...",
    "x": 1.25,
    "y": 0,
    "z": 0
  }
}
```

---

## 🧠 遊戲核心機制

### Server Authoritative Movement
- client 不可直接控制座標
- server 控制速度與距離

### Tick Loop
- 每 50ms 更新一次

### Player State
memory → dirty → batch write DB

### World
GetHeight(x, z)

---

## 💾 Storage

- SQLite（本地）

---

## 📌 下一步

### Gameplay
- Inventory
- Gathering
- Crafting

### World
- Chunk
- Resource spawn

---

## 🏁 狀態

Real-time Multiplayer Game Server Core
