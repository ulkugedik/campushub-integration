# CampusHub Sistem Mimarisi

## 1. Genel Mimari

```mermaid
flowchart TD
    Browser["Web Browser (React / Vite)"] -->|"HTTP /api/*"| Gateway["API Gateway (Port 8000 - TypeScript)"]
    Browser -->|"WebSocket /ws"| LiveData["Live Data Service (Port 8080 - Go)"]

    Gateway -->|"HTTP /auth/*, /users/*"| Auth["Auth Service (Port 8002 - Java)"]
    Gateway -->|"HTTP /clubs, /events"| ClubEvent["Club & Event Service (Port 8003 - Python)"]
    Gateway -->|"HTTP /registrations"| Registration["Registration Service (Port 8004 - C#)"]
    Gateway -->|"HTTP /stream/start"| LiveData

    ClubEvent -->|"POST /ai/classify"| AI["AI Inference Service (Port 8005 - Python)"]
    Registration -->|"GET /events/{id}"| ClubEvent

    Auth --> AuthDB[("auth_db (PostgreSQL)")]
    ClubEvent --> EventDB[("campushub_events.db (SQLite)")]
    Registration --> RegDB[("registrations.db (SQLite)")]
    LiveData --> CSV["events_converted.csv (1M satır)"]
```

## 2. Temel Mimari Kurallar

1. **Veritabanı İzolasyonu:** Hiçbir mikroservis başka bir mikroservisin veritabanına doğrudan bağlanamaz.
   - `Registration Service`, etkinlik varlığı ve kontenjan bilgisi için `Club & Event Service` API'sini (`GET /events/{id}`) çağırır.
   - `Club & Event Service`, etkinlik oluştururken kategori tahmini için `AI Service` API'sini (`POST /ai/classify`) çağırır.
2. **Ortak Sağlık Kontrolü (`GET /health`):**
   ```json
   {
     "service": "service-name",
     "status": "UP",
     "version": "1.0.0"
   }
   ```
3. **Ortak Hata Formatı:**
   ```json
   {
     "error": "ERROR_CODE",
     "message": "Human readable explanation."
   }
   ```
4. **Dayanıklılık Beklentileri:**
   - Servisler arası HTTP çağrılarında timeout tanımlıdır (varsayılan `5s`); sonsuz bekleme yapılmaz.
   - `AI Service` kapalıysa veya timeout olursa etkinlik oluşturma engellenmez; kategori `["OTHER"]` olarak kaydedilir.
   - `Club & Event Service` kapalıysa `Registration Service` kayıt oluşturmaz ve `502/503` hata döner.
   - Aynı kullanıcının aynı etkinliğe ikinci kez kayıt olması `409 CONFLICT` ile engellenir.
