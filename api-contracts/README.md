# CampusHub API Sözleşmeleri

Bu klasör tüm mikroservislerin üzerinde anlaştığı HTTP / WebSocket sözleşmelerini içerir.

- [ai-classify.openapi.yaml](ai-classify.openapi.yaml) — Grup 5 (AI Inference Service) OpenAPI şeması
- [club-event-api.md](club-event-api.md) — Grup 3 (Club & Event Service) API ve AI entegrasyon sözleşmesi

## Servis Bazlı Özet Endpoint Tablosu

### 1. Auth Service (`http://auth-service:8002`)
- `GET /health`
- `POST /auth/register` -> `{ "name", "email", "password" }` -> `201 { "id", "name", "email" }`
- `POST /auth/login` -> `{ "email", "password" }` -> `200 { "token", "userId" }`
- `GET /users/{id}` -> `200 { "id", "name", "email", "role" }`

### 2. Club & Event Service (`http://club-event-service:8003`)
- `GET /health` ve `GET /health/dependencies`
- `POST /clubs`, `GET /clubs`, `GET /clubs/{id}`, `GET /clubs/{id}/events`
- `POST /events` -> AI servisini çağırarak `categories` listesi ile kaydeder
- `GET /events?clubId=&category=`, `GET /events/{id}`

### 3. Registration Service (`http://registration-service:8004`)
- `GET /health`
- `POST /registrations` -> `{ "userId", "eventId" }` -> Önce `GET /events/{eventId}` çağırır, `201 { "registrationId", "userId", "eventId", "status": "REGISTERED" }`
- `GET /registrations?userId=`, `GET /registrations/me`
- `DELETE /registrations/{id}`

### 4. AI Inference Service (`http://ai-service:8005`)
- `GET /health`
- `POST /ai/classify` -> `{ "text": "..." }` -> `200 { "predictions": [{ "category": "TECHNOLOGY", "confidence": 0.91 }] }`

### 5. Live Data Service (`http://live-data-service:8080`)
- `GET /health`
- `WS /ws` -> Anlık `LiveEventMessage` (`{ "timestamp", "userId", "eventId", "action" }`) yayını
- `POST /stream/start` -> `{ "rate": 50 }` (hedeflenen kontrol endpoint'i)

### 6. API Gateway (`http://localhost:8000`)
- `GET /health`
- `/api/auth/*`, `/api/clubs/*`, `/api/events/*`, `/api/registrations/*`, `/api/stream/start`
