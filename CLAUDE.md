# Paprika Messenger — Backend

Go 1.24 REST + WebSocket сервер для мессенджера. Фреймворк: Echo v4.
tsst
## Stack

- **Framework**: Echo v4.13
- **DB**: PostgreSQL + GORM + Goose migrations
- **Cache**: Redis
- **Storage**: MinIO (S3-compatible, Selectel)
- **Auth**: JWT (golang-jwt/jwt v5)
- **Push**: Firebase Cloud Messaging
- **Logging**: Uber Zap
- **Rate limiting**: golang.org/x/time/rate

## Структура

```
├── main.go                  # Инициализация, все маршруты
├── internal/
│   ├── handlers/            # HTTP/WebSocket хэндлеры (16 файлов)
│   │   ├── auth.go          # /register, /login
│   │   ├── chat.go          # /chats CRUD
│   │   ├── messages.go      # /chats/:id/messages
│   │   ├── calls.go         # /calls CRUD + signaling
│   │   ├── ws.go            # WebSocket manager + event router
│   │   ├── stories.go       # /stories
│   │   ├── profile.go       # /me, /users/:id
│   │   ├── media.go         # /media/upload
│   │   └── ...
│   ├── models/              # GORM модели (User, Chat, Message, Call, Story, ...)
│   ├── database/            # PostgreSQL подключение
│   ├── auth/                # JWT генерация/валидация
│   ├── realtime/            # GlobalManager — WebSocket per-user broadcast
│   ├── media/               # S3 сервис (MinIO)
│   ├── fcm/                 # Firebase push notifications
│   ├── cache/               # Redis клиент
│   ├── middleware/           # Auth middleware, rate limiter
│   ├── crypto/              # AES + Diffie-Hellman
│   ├── bot/                 # Bot engine + webhook
│   ├── validation/          # Validator v10
│   ├── transport/           # Protocol types (WebSocket events)
│   ├── logger/              # Zap init
│   └── constants/
├── migrations/              # Goose SQL миграции (auto-run при старте)
├── api/                     # OpenAPI spec
├── k8s/                     # Kubernetes manifests
└── docker-compose.yml       # Локальная разработка
```

## Запуск

```bash
cp .env.example .env         # заполни переменные
docker-compose up -d         # поднять postgres + redis + minio
go run main.go
```

### Обязательные env переменные

```
JWT_SECRET=
DB_HOST=, DB_USER=, DB_PASSWORD=, DB_NAME=
```

### Опциональные

```
MINIO_ENDPOINT=, MINIO_ACCESS_KEY=, MINIO_SECRET_KEY=, MINIO_BUCKET=
FIREBASE_CREDENTIALS_JSON=    # для FCM push
REDIS_URL=                    # redis://localhost:6379
PORT=8080
```

## Миграции

Goose запускается автоматически при старте через `migrations.Run(sqlDB)`. Файлы: `migrations/000X_*.sql`.

## API маршруты

```
POST   /register, /login
GET    /health
GET    /me, POST /me/profile, POST /me/avatar
GET    /users/search, GET /users/:id
POST   /chats, GET /chats, GET /chats/:id
POST   /chats/:id/messages, GET /chats/:id/messages
POST   /chats/:id/members, POST /chats/:id/read
GET    /stories, POST /stories
POST   /media/upload, GET /media/:filename
POST   /calls, GET /calls/history
POST   /calls/:id/accept, /calls/:id/reject, /calls/:id/end
GET    /ws                   # WebSocket upgrade
```

## WebSocket события

Клиент посылает JSON `{"type": "...", ...}`:

| Тип | Описание |
|-----|----------|
| `message:new` | Новое сообщение |
| `message:status` | Статус доставки/прочтения |
| `user:typing` | Индикатор печати |
| `call:offer` | SDP offer для WebRTC |
| `call:answer` | SDP answer |
| `call:ice_candidate` | ICE кандидат |

`GlobalManager` хранит `map[userID]WebSocket` и рассылает события конкретному пользователю.

## Звонки (полностью готово)

- `Call` модель: caller_id, callee_id, call_type (audio/video), status (initiated/ringing/active/ended/missed/rejected), duration
- `InitiateCall` → создаёт запись в БД + FCM уведомление + WebSocket broadcast
- WebSocket только пробрасывает SDP/ICE (TURN/STUN сервер нужен отдельно)
- **Не хватает**: TURN/STUN сервер, медиа-трансляция — это на стороне Android (WebRTC)

## Rate limiting

Auth endpoints (`/register`, `/login`): 5 req/min per IP.

## Добавление нового хэндлера

1. Создай `internal/handlers/foo.go` с методами на `*Handlers`
2. Зарегистрируй маршрут в `main.go`
3. Если нужна новая таблица — создай Goose миграцию в `migrations/`
