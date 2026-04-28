# openworld-server

Go backend for a **real-time multiplayer open-world survival game**.

目前專案已經從「多人連線核心」推進到 **Phase 2：互動層 / 可玩 Demo**。

---

## 🎯 目前進度

目前已具備一個可展示的多人 open-world demo：

```txt
登入 / 建立玩家
→ WebSocket 連線
→ 玩家移動同步
→ 看到其他玩家
→ 地圖上生成資源
→ 靠近資源按 E 採集
→ 背包更新
→ 資源消失
→ 資源定時重生
```

---

## ✅ 已完成

### 基礎系統

- Auth（JWT）
- Player 建立 / 查詢
- SQLite 本地持久化
- WebSocket 即時連線
- Player State（記憶體世界狀態）
- Server Authoritative Movement
- Tick Loop（固定時間更新）
- Position Persistence（定期寫回 DB）
- 多玩家同步 broadcast
- 世界邊界限制 `ClampPosition`

### 世界與資源

- `World`
- `ResourceNode`
- `ResourceType`
- `ResourceConfig`
- 資源隨機生成
- 採集後資源移除
- 資源定時重生
- 重生後可重新隨機位置
- 資源 snapshot 初始同步

目前資源：

```txt
tree → wood
rock → stone
```

### 採集與背包

- `player.gather`
- server 根據玩家目前位置判斷附近資源
- 採集距離驗證
- 採集成功後：
    - resource inactive
    - inventory add item
    - 回傳 `inventory.updated`
    - 廣播 `resource.removed`
- 玩家登入 / 連線時回傳 `inventory.snapshot`

### 前端 Demo

- 登入 / 建立角色
- WebSocket 連線
- 玩家移動
- camera 跟隨玩家
- 資源顯示
- 可採集資源高亮
- Press E 提示
- 背包 UI
- 採集浮字：
    - 🪵 Wood +3
    - 🪨 Stone +2
- `resource.spawned` 後資源重新顯示

---

## 🧠 核心設計理念

### Movement

```txt
Client → 傳 input 方向
Server → 根據速度 / dt 計算位置
Server → 更新 State
Server → 廣播 player.moved
```

Client 不直接決定座標，server 是 authoritative source。

### Gathering

```txt
Client → player.gather
Server → 讀取玩家當前位置
Server → 找附近 active resource
Server → 移除 resource
Server → 寫入 inventory
Server → 回傳 inventory.updated
Server → 廣播 resource.removed
```

### Resource Respawn

```txt
resource.removed
→ 設定 RespawnAt
→ ResourceRespawnLoop 定期檢查
→ 到期 Active=true
→ 廣播 resource.spawned
```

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
│   │       ├── client.go
│   │       ├── handler.go
│   │       ├── hub.go
│   │       ├── message.go
│   │       ├── protocol.go
│   │       └── resource_snapshot.go
│   ├── domain/
│   │   ├── inventory/
│   │   ├── item/
│   │   ├── player/
│   │   └── world/
│   │       ├── resource.go
│   │       ├── resource_config.go
│   │       ├── resource_spawn.go
│   │       └── world.go
│   ├── infrastructure/
│   │   ├── persistence/sqlstore/
│   │   └── security/
│   ├── runtime/
│   │   ├── game_runtime.go
│   │   ├── resource_respawn_loop.go
│   │   ├── saver.go
│   │   └── tick_loop.go
│   ├── shared/
│   │   └── jsonutil/
│   └── usecase/
│       ├── auth/
│       ├── gather/
│       └── player/
├── saves/
└── README.md
```

---

## 🚀 運行方式

```bash
go run ./cmd/server
```

或依照專案 Makefile / config 設定啟動。

---

## 🔐 HTTP API

```txt
POST /api/v1/auth/login
POST /api/v1/players
GET  /api/v1/players/me
```

---

## 🌐 WebSocket

```txt
ws://localhost:8080/ws?token=<accessToken>
```

---

## 📡 WebSocket Protocol

### Client → Server

#### Player Input

```json
{
  "type": "player.input",
  "data": {
    "dx": 1,
    "dz": 0
  }
}
```

#### Gather

```json
{
  "type": "player.gather"
}
```

> 採集不需要 client 傳座標，server 會使用玩家目前 authoritative position。

---

### Server → Client

#### World Init

玩家連線後收到目前自己的狀態、其他玩家與資源。

```json
{
  "type": "world.init",
  "data": {
    "self": {
      "playerId": "...",
      "x": 0,
      "y": 0,
      "z": 0
    },
    "players": [],
    "resources": []
  }
}
```

#### Resource Snapshot

```json
{
  "type": "resource.snapshot",
  "data": {
    "resources": [
      {
        "id": "tree_1",
        "type": "tree",
        "x": 3,
        "z": 2,
        "active": true
      }
    ]
  }
}
```

#### Inventory Snapshot

```json
{
  "type": "inventory.snapshot",
  "data": {
    "wood": 3,
    "stone": 2
  }
}
```

#### Player Moved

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

#### Inventory Updated

```json
{
  "type": "inventory.updated",
  "data": {
    "wood": 6,
    "stone": 2
  }
}
```

#### Resource Removed

```json
{
  "type": "resource.removed",
  "data": {
    "id": "tree_1",
    "type": "tree"
  }
}
```

#### Resource Spawned

```json
{
  "type": "resource.spawned",
  "data": {
    "resource": {
      "id": "tree_1",
      "type": "tree",
      "x": 5.2,
      "z": -1.8,
      "active": true
    }
  }
}
```

---

## 🧩 核心 Domain

### Resource

資源是世界上的可互動節點。

```txt
ResourceNode = 世界上的實體資源
ResourceType = tree / rock
ResourceDrop = 採集後產出的 item
```

目前設計：

```txt
ResourceTypeTree → ItemWood
ResourceTypeRock → ItemStone
```

### Item / Inventory

物品與背包分離於 world resource。

```txt
world.ResourceNode = 世界物件
item.ItemID        = 背包物品
inventory          = 玩家擁有的 item 數量
```

---

## 💾 Storage

- SQLite 本地資料庫
- Player position 會定期由 memory state 寫回 DB
- Inventory 由 repository 寫入 DB

---

## 🧪 Demo 操作

1. 開啟 demo HTML
2. 輸入帳號 ID，例如：`playerA`
3. 按 Start / Login
4. 使用 WASD 移動
5. 靠近 tree / rock
6. 按 E 採集
7. 觀察：
    - 資源消失
    - 背包增加
    - 浮出 🪵 Wood +3 / 🪨 Stone +2
    - 過一段時間資源重生

---

## 📌 Phase 2 剩餘項目

### 高優先

- CooldownStore
    - 避免玩家狂按 `E`
    - 建議做成 domain interface + memory implementation
- `player.left` 廣播
    - 玩家離線後其他 client 移除該玩家
- Inventory domain 整理
    - `ItemStack`
    - `Add / Remove / HasEnough`

### 中優先

- Crafting 最小版
    - wood + stone → tool
- Tool / 裝備影響採集結果
    - 空手採集 wood x1
    - 斧頭採集 wood x3
- Resource config 外部化
    - 目前是 in-code config
    - 之後可改 JSON / DB

### 可延後

- Action / Channeling 系統
    - 採集需要時間
    - 移動可打斷
- Chunk-based resource sync
- AOI / 區域廣播
- NPC / 怪物 / 戰鬥

---

## 🏁 目前狀態

```txt
Phase 1：基礎連線 ✅ 完成
Phase 2：互動層 / 可玩 Demo 🟡 進行中，核心已完成
Phase 3：Crafting / Tool / Combat ⏳ 尚未開始
```

目前已達成：

```txt
Real-time Multiplayer OpenWorld Playable Prototype
```
