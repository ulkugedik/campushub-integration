# CampusHub Integration

Bu repository, **Programlama Dilleri** dersi dönem projesi **CampusHub** mikroservislerini tek noktadan orkestre etmek, API sözleşmelerini toplamak ve tüm sistemi `docker compose up -d` ile ayağa kaldırmak için oluşturulmuştur.

## 1. Klasör Yapısı

Tüm servis repoları `campushub-integration` ile aynı üst dizinde (kardeş klasör olarak) yer almalıdır:

```text
parent-dir/
├── campushub-integration/         # Bu repo (docker-compose.yml, docs, contracts)
├── campushub-web-gateway/         # Grup 1 - Web UI + API Gateway (TypeScript/React)
├── campushub-auth-service/        # Grup 2 - User & Auth Service (Java / Spring Boot)
├── campushub-club-event-service/  # Grup 3 - Club & Event Service (Python / FastAPI)
├── campushub-registration-service/# Grup 4 - Registration Service (C# / ASP.NET Core)
├── campushub-ai-service/          # Grup 5 - AI Inference Service (Python / FastAPI)
└── campushub-live-data-service/   # Grup 6 - Live Data Service (Go)
```

Tüm mevcut servis repolarını tek seferde klonlamak için:

```powershell
.\scripts\clone-services.ps1
```

## 2. Hızlı Başlangıç

1. Ortam dosyasını oluşturun:
   ```bash
   cp .env.example .env
   ```
2. Servisleri derleyip başlatın (ilk testlerde hızlı açılış için `.env` içinde `CLASSIFIER_BACKEND=fake` bırakabilirsiniz):
   ```bash
   docker compose up -d --build
   ```
3. Gerçek AI modeliyle (mDeBERTa, CPU üzerinde) çalıştırmak için `.env` içinde `CLASSIFIER_BACKEND=real` yapıp tekrar başlatın:
   ```bash
   docker compose up -d --build
   ```
4. Tüm servislerin sağlık durumunu kontrol edin:
   ```powershell
   .\scripts\check-health.ps1
   ```
5. Durdurmak için:
   ```bash
   docker compose down
   ```

## 3. Servis Portları ve Sağlık Kontrolleri

| Servis | Teknoloji | Container Adı | Port | Health Endpoint |
| :--- | :--- | :--- | :--- | :--- |
| Web + API Gateway | TypeScript / Node.js | `gateway-container` | `8000` | `GET /health` |
| Auth Service | Java / Spring Boot | `auth-container` | `8002` | `GET /health` |
| Club & Event Service | Python / FastAPI | `event-container` | `8003` | `GET /health` |
| Registration Service | C# / ASP.NET Core | `registration-container` | `8004` | `GET /health` |
| AI Inference Service | Python / FastAPI | `ai-container` | `8005` | `GET /health` |
| Live Data Service | Go / WebSocket | `live-data-container` | `8080` | `GET /health` |

## 4. Entegrasyon Takip Listesi

- [x] `campushub-integration` iskeleti, ortak `.env.example`, `docker-compose.yml` ve sözleşmeler oluşturuldu
- [ ] `campushub-auth-service`: `application.properties` `src/main/resources/` altına taşındı ve port `8002` sabitlendi
- [ ] `campushub-live-data-service`: `/health` JSON formatına çevrildi, mutex + camelCase JSON + `POST /stream/start` eklendi
- [ ] `campushub-web-gateway`: `control` ve `cloud/docker-setup` branch'leri `main`'e alındı, Auth route'ları (`/auth/*`) hizalandı
- [ ] `campushub-registration-service`: C# ASP.NET Core servisi eklendi ve `docker-compose.yml` içinde aktifleştirildi
- [ ] `campushub-web-gateway/frontend`: Giriş, Ana Sayfa, Etkinlik/Kayıt ve Canlı Dashboard ekranları tamamlandı
- [ ] Uçtan uca demo ve hata/dayanıklılık senaryoları doğrulandı
