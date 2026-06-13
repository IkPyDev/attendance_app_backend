# 📋 Ikrombek Backend — To'liq Loyiha Hujjati

## 1. Umumiy Ma'lumot

**Loyiha nomi:** `ikrombek-backend`  
**Texnologiya:** Go (Golang) 1.26.2  
**Framework:** [Gin](https://github.com/gin-gonic/gin) (HTTP web framework)  
**Ma'lumotlar bazasi:** SQLite (modernc.org/sqlite — pure Go drayveri)  
**Autentifikatsiya:** JWT (JSON Web Tokens) — access + refresh token  
**API Hujjatlari:** Swagger (swaggo/gin-swagger)  
**Port:** 8080 (default)

### Loyiha Maqsadi
Bu loyiha — **davomat (attendance) boshqaruv tizimi**. Xodimlar ish joyiga kelganida QR kod yoki ilova orqali **check-in** va **check-out** qiladi. Admin esa yangi foydalanuvchilarni tasdiqlaydi va kunlik davomat hisobotini ko'radi.

---

## 2. Loyiha Tuzilmasi (Arxitektura)

```mermaid
graph TB
    subgraph "Loyiha Tuzilmasi"
        ROOT["ikrombek-backend/"]
        MAIN["main.go — Dastur kirish nuqtasi"]
        CONFIG_DIR["config/"]
        CONFIG["config.go — Sozlamalar"]
        DB_DIR["db/"]
        DB["db.go — Ma'lumotlar bazasi + migratsiya"]
        MODELS_DIR["models/"]
        M1["user.go"]
        M2["attendance.go"]
        M3["location.go"]
        HANDLERS_DIR["handlers/"]
        H1["auth.go — Ro'yxatdan o'tish, Login, Token yangilash"]
        H2["admin.go — Foydalanuvchilarni boshqarish"]
        H3["attendance.go — Check-in/Check-out"]
        H4["location.go — Joylashuv ma'lumotlari"]
        MIDDLEWARE_DIR["middleware/"]
        MW["auth.go — JWT tekshirish + Admin huquqi"]
        ROUTES_DIR["routes/"]
        RT["routes.go — Barcha marshrutlar"]
        CMD["cmd/seed/main.go — Boshlang'ich ma'lumotlar"]
        DATA["data/app.db — SQLite fayli"]
        UPLOADS["uploads/ — Foydalanuvchi rasmlari"]
        DOCS_DIR["docs/"]
        DOCS["swagger.json, swagger.yaml, docs.go"]
    end
    
    ROOT --> MAIN
    ROOT --> CONFIG_DIR --> CONFIG
    ROOT --> DB_DIR --> DB
    ROOT --> MODELS_DIR
    MODELS_DIR --> M1
    MODELS_DIR --> M2
    MODELS_DIR --> M3
    ROOT --> HANDLERS_DIR
    HANDLERS_DIR --> H1
    HANDLERS_DIR --> H2
    HANDLERS_DIR --> H3
    HANDLERS_DIR --> H4
    ROOT --> MIDDLEWARE_DIR --> MW
    ROOT --> ROUTES_DIR --> RT
    ROOT --> CMD
    ROOT --> DATA
    ROOT --> UPLOADS
    ROOT --> DOCS_DIR --> DOCS
```

---

## 3. Ma'lumotlar Bazasi Sxemasi (Database Schema)

```mermaid
erDiagram
    USERS {
        INTEGER id PK "AUTO INCREMENT"
        TEXT username UK "UNIQUE, NOT NULL"
        TEXT password "NOT NULL (bcrypt hash)"
        TEXT phone "NOT NULL"
        TEXT email UK "UNIQUE, NOT NULL"
        TEXT photo_url "DEFAULT ''"
        TEXT status "DEFAULT 'pending' — pending/approved/rejected"
        INTEGER is_admin "DEFAULT 0 — 0=oddiy, 1=admin"
        DATETIME created_at "DEFAULT CURRENT_TIMESTAMP"
    }
    
    LOCATIONS {
        INTEGER id PK "AUTO INCREMENT"
        REAL lat "NOT NULL — kenglik"
        REAL lng "NOT NULL — uzunlik"
        REAL radius_meters "DEFAULT 100 — radiusi metrda"
    }
    
    ATTENDANCES {
        INTEGER id PK "AUTO INCREMENT"
        INTEGER user_id FK "NOT NULL — REFERENCES users(id)"
        TEXT date "NOT NULL — YYYY-MM-DD formati"
        DATETIME check_in "Kelish vaqti"
        DATETIME check_out "Ketish vaqti"
    }
    
    USERS ||--o{ ATTENDANCES : "1 user → ko'p attendance"
```

### Jadval Tafsilotlari

#### `users` jadvali
| Ustun | Tur | Cheklov | Tavsif |
|-------|-----|---------|--------|
| `id` | INTEGER | PRIMARY KEY, AUTOINCREMENT | Unikal identifikator |
| `username` | TEXT | NOT NULL, UNIQUE | Foydalanuvchi nomi (login) |
| `password` | TEXT | NOT NULL | bcrypt bilan hashlangan parol |
| `phone` | TEXT | NOT NULL | Telefon raqami |
| `email` | TEXT | NOT NULL, UNIQUE | Email manzili |
| `photo_url` | TEXT | DEFAULT '' | Profil rasmi yo'li (`/uploads/...`) |
| `status` | TEXT | DEFAULT 'pending' | Holat: `pending`, `approved`, `rejected` |
| `is_admin` | INTEGER | DEFAULT 0 | 0 = oddiy foydalanuvchi, 1 = admin |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | Ro'yxatdan o'tgan vaqti |

#### `locations` jadvali
| Ustun | Tur | Cheklov | Tavsif |
|-------|-----|---------|--------|
| `id` | INTEGER | PRIMARY KEY, AUTOINCREMENT | Unikal identifikator |
| `lat` | REAL | NOT NULL | Geografik kenglik (latitude) |
| `lng` | REAL | NOT NULL | Geografik uzunlik (longitude) |
| `radius_meters` | REAL | DEFAULT 100 | Ruxsat etilgan radius metrda |

#### `attendances` jadvali
| Ustun | Tur | Cheklov | Tavsif |
|-------|-----|---------|--------|
| `id` | INTEGER | PRIMARY KEY, AUTOINCREMENT | Unikal identifikator |
| `user_id` | INTEGER | NOT NULL, FOREIGN KEY → users(id) | Foydalanuvchi ID si |
| `date` | TEXT | NOT NULL | Sana (`YYYY-MM-DD` formatda) |
| `check_in` | DATETIME | NULL | Kelish vaqti |
| `check_out` | DATETIME | NULL | Ketish vaqti |

> **UNIQUE INDEX:** `idx_attendance_user_date ON attendances(user_id, date)` — bir foydalanuvchi bir kunda faqat bitta attendance yozuvi bo'lishi mumkin.

---

## 4. Autentifikatsiya Oqimi (Authentication Flow)

```mermaid
sequenceDiagram
    participant User as 📱 Foydalanuvchi
    participant API as 🖥️ Backend API
    participant DB as 💾 SQLite
    participant Admin as 👑 Admin

    Note over User, Admin: 1. RO'YXATDAN O'TISH
    User->>API: POST /api/auth/register (username, password, phone, email, photo)
    API->>API: Parolni bcrypt bilan hashlash
    API->>API: Rasmni /uploads/ ga saqlash
    API->>DB: INSERT INTO users (status='pending')
    API->>User: 201 "registered, waiting for admin approval"
    
    Note over User, Admin: 2. ADMIN TASDIQLASHI
    Admin->>API: GET /api/admin/users?status=pending
    API->>DB: SELECT ... WHERE status='pending'
    API->>Admin: Kutayotgan foydalanuvchilar ro'yxati
    Admin->>API: POST /api/admin/approve/2
    API->>DB: UPDATE users SET status='approved' WHERE id=2
    API->>Admin: 200 "user approved"
    
    Note over User, Admin: 3. LOGIN
    User->>API: POST /api/auth/login (username, password)
    API->>DB: SELECT ... WHERE username=?
    API->>API: status='approved' ekanini tekshirish
    API->>API: bcrypt bilan parolni solishtirish
    API->>API: JWT access token (15 min) yaratish
    API->>API: JWT refresh token (7 kun) yaratish
    API->>User: 200 {access_token, refresh_token}
    
    Note over User, Admin: 4. HIMOYALANGAN SO'ROVLAR
    User->>API: GET /api/location (Authorization: Bearer <access_token>)
    API->>API: JWT tokenni tekshirish (middleware)
    API->>DB: Ma'lumotlarni olish
    API->>User: 200 {location, attendance, user}
    
    Note over User, Admin: 5. TOKEN YANGILASH
    User->>API: POST /api/auth/refresh {refresh_token}
    API->>API: Refresh tokenni tekshirish
    API->>API: Yangi access token yaratish
    API->>User: 200 {access_token}
```

### Token Xususiyatlari
| Token turi | Muddat | Secret | Ishlatilish |
|------------|--------|--------|-------------|
| Access Token | 15 daqiqa | `JWT_SECRET` | Har bir so'rovda `Authorization: Bearer` headerida |
| Refresh Token | 7 kun | `REFRESH_SECRET` | Access token muddati o'tganda yangilash uchun |

### JWT Claims (Token ichidagi ma'lumotlar)
```go
type Claims struct {
    UserID  int64  `json:"user_id"`   // Foydalanuvchi ID si
    IsAdmin bool   `json:"is_admin"`  // Admin huquqi bormi
    jwt.RegisteredClaims               // exp, iat va boshqalar
}
```

---

## 5. API Endpointlari (Marshrutlar)

```mermaid
graph LR
    subgraph "🔓 Ochiq (Public)"
        R1["POST /api/auth/register"]
        R2["POST /api/auth/login"]
        R3["POST /api/auth/refresh"]
    end
    
    subgraph "🔒 Himoyalangan (Auth Required)"
        R4["GET /api/location"]
        R5["POST /api/attendance/checkin"]
        R6["POST /api/attendance/checkout"]
    end
    
    subgraph "👑 Faqat Admin"
        R7["GET /api/admin/users"]
        R8["POST /api/admin/approve/:id"]
        R9["POST /api/admin/reject/:id"]
        R10["GET /api/attendance/daily"]
    end
    
    subgraph "📄 Hujjat"
        R11["GET /swagger/*any"]
    end
    
    subgraph "📁 Statik"
        R12["GET /uploads/*"]
    end
```

### Batafsil Endpoint Jadvali

| # | Metod | Yo'l | Auth | Admin | Tavsif |
|---|-------|------|------|-------|--------|
| 1 | POST | `/api/auth/register` | ❌ | ❌ | Yangi foydalanuvchi ro'yxatdan o'tadi (multipart/form-data) |
| 2 | POST | `/api/auth/login` | ❌ | ❌ | Login qilish, access + refresh token olish |
| 3 | POST | `/api/auth/refresh` | ❌ | ❌ | Yangi access token olish (refresh token bilan) |
| 4 | GET | `/api/location` | ✅ | ❌ | Joylashuv, bugungi davomat va foydalanuvchi rasmi |
| 5 | POST | `/api/attendance/checkin` | ✅ | ❌ | Kelganini qayd etish |
| 6 | POST | `/api/attendance/checkout` | ✅ | ❌ | Ketganini qayd etish |
| 7 | GET | `/api/admin/users` | ✅ | ✅ | Foydalanuvchilar ro'yxati (status bo'yicha filter) |
| 8 | POST | `/api/admin/approve/:id` | ✅ | ✅ | Foydalanuvchini tasdiqlash |
| 9 | POST | `/api/admin/reject/:id` | ✅ | ✅ | Foydalanuvchini rad etish |
| 10 | GET | `/api/attendance/daily` | ✅ | ✅ | Kunlik davomat hisoboti (sana bo'yicha) |
| 11 | GET | `/swagger/*any` | ❌ | ❌ | Swagger UI |
| 12 | GET | `/uploads/*` | ❌ | ❌ | Statik rasmlar |

---

## 6. Middleware Qatlami

```mermaid
graph TD
    REQUEST["📱 So'rov keldi"] --> CHECK_HEADER{"Authorization\nheader bormi?"}
    CHECK_HEADER -->|Yo'q| REJECT_401["❌ 401 Unauthorized\n'token required'"]
    CHECK_HEADER -->|Ha| PARSE_TOKEN{"Bearer tokeni\nparsing qilish"}
    PARSE_TOKEN -->|Noto'g'ri| REJECT_401_2["❌ 401 Unauthorized\n'invalid token'"]
    PARSE_TOKEN -->|To'g'ri| SET_CONTEXT["✅ Kontekstga yozish:\nuser_id, is_admin"]
    SET_CONTEXT --> NEXT{"Admin endpoint\nmi?"}
    NEXT -->|Yo'q| HANDLER["✅ Handler bajariladi"]
    NEXT -->|Ha| CHECK_ADMIN{"is_admin == true?"}
    CHECK_ADMIN -->|Yo'q| REJECT_403["❌ 403 Forbidden\n'admin only'"]
    CHECK_ADMIN -->|Ha| HANDLER
```

### Middleware funksiyalari:
1. **`middleware.Auth(secret)`** — JWT tokenni tekshiradi va `user_id`, `is_admin` qiymatlarini Gin kontekstiga yozadi
2. **`middleware.AdminOnly()`** — Kontekstdan `is_admin` qiymatini tekshiradi, `true` bo'lmasa 403 qaytaradi

---

## 7. Foydalanuvchi Holatlari (User Status Flow)

```mermaid
stateDiagram-v2
    [*] --> pending: Ro'yxatdan o'tish
    pending --> approved: Admin tasdiqladi
    pending --> rejected: Admin rad etdi
    approved --> [*]: Login qilish mumkin
    rejected --> [*]: Login qilolmaydi

    note right of pending
        Yangi ro'yxatdan o'tgan
        foydalanuvchi shu holatda bo'ladi.
        Login qilolmaydi.
    end note
    
    note right of approved
        Faqat shu holatdagi
        foydalanuvchilar login
        qila oladi.
    end note
```

---

## 8. Davomat (Attendance) Oqimi

```mermaid
sequenceDiagram
    participant App as 📱 Mobil Ilova
    participant API as 🖥️ Backend
    participant DB as 💾 SQLite

    Note over App, DB: KELISH (CHECK-IN)
    App->>API: POST /api/attendance/checkin
    API->>DB: Bugun allaqachon check-in bormi?
    DB->>API: Natija
    
    alt Allaqachon check-in qilgan
        API->>App: 409 "already checked in today"
    else Hali qilmagan
        API->>DB: INSERT attendances (user_id, date, check_in)
        API->>App: 200 "checked in" + vaqt
    end

    Note over App, DB: KETISH (CHECK-OUT)
    App->>API: POST /api/attendance/checkout
    API->>DB: Bugungi attendance yozuvini tekshirish
    DB->>API: check_in va check_out qiymatlari
    
    alt Check-in qilmagan
        API->>App: 400 "not checked in yet"
    else Allaqachon check-out qilgan
        API->>App: 409 "already checked out today"
    else Check-in bor, check-out yo'q
        API->>DB: UPDATE attendances SET check_out = NOW()
        API->>App: 200 "checked out" + vaqt
    end
```

### Davomat Holatlari Jadvali
| check_in | check_out | Holat |
|----------|-----------|-------|
| `null` | `null` | ❌ Hali kelmagan |
| `"2026-05-21 08:30:00"` | `null` | ✅ Kelgan, hali ketmagan |
| `"2026-05-21 08:30:00"` | `"2026-05-21 17:00:00"` | ✅✅ Kelgan ham, ketgan ham |

---

## 9. Joylashuv (Location) Tizimi

```mermaid
graph TB
    subgraph "Joylashuv Tekshiruvi"
        LOC_DB["💾 SQLite: locations jadvali\nlat=41.3288231\nlng=69.2752801\nradius=20m"]
        API_LOC["🖥️ GET /api/location"]
        MOBILE["📱 Mobil ilova"]
        
        MOBILE -->|"So'rov yuboradi"| API_LOC
        API_LOC -->|"Joylashuv ma'lumotini oladi"| LOC_DB
        API_LOC -->|"lat, lng, radius qaytaradi"| MOBILE
    end
    
    subgraph "Mobil ilova tomoni"
        GPS["📍 GPS koordinatalarini oladi"]
        COMPARE["📐 Masofani hisoblaydi"]
        DECISION{"Radius ichida\nmi?"}
        ALLOW["✅ Check-in ruxsat"]
        DENY["❌ Juda uzoqda"]
        
        GPS --> COMPARE
        COMPARE --> DECISION
        DECISION -->|Ha| ALLOW
        DECISION -->|Yo'q| DENY
    end
```

> **Muhim:** Backend faqat joylashuv koordinatalarini qaytaradi. Masofani tekshirish **mobil ilova** tomonida amalga oshiriladi.

### Default Joylashuv (Seed)
- **Koordinatalar:** lat=41.3288231, lng=69.2752801 (Toshkent markazi)
- **Radius:** 20 metr

---

## 10. Umumiy Arxitektura Diagrammasi

```mermaid
graph TB
    subgraph "Frontend (Mobil Ilova)"
        MOBILE["📱 Mobile App"]
    end
    
    subgraph "Backend Server :8080"
        GIN["Gin Router"]
        
        subgraph "Middleware"
            AUTH_MW["🔐 JWT Auth"]
            ADMIN_MW["👑 Admin Only"]
        end
        
        subgraph "Handlers"
            AUTH_H["AuthHandler\n- Register\n- Login\n- Refresh"]
            ADMIN_H["AdminHandler\n- ListUsers\n- Approve\n- Reject"]
            ATT_H["AttendanceHandler\n- CheckIn\n- CheckOut\n- DailyReport"]
            LOC_H["LocationHandler\n- GetLocation"]
        end
        
        subgraph "Data Layer"
            DB_PKG["db.DB (global *sql.DB)"]
            SQLITE["💾 SQLite\ndata/app.db"]
        end
        
        STATIC["📁 /uploads/\nStatik rasmlar"]
        SWAGGER["📄 /swagger/\nAPI hujjatlari"]
    end
    
    subgraph "Tashqi xizmatlar"
        NGROK["🌐 ngrok\nHTTP tunnel"]
    end
    
    MOBILE -->|"HTTPS"| NGROK
    NGROK -->|"HTTP :8080"| GIN
    GIN --> AUTH_H
    GIN -->|"Auth MW"| AUTH_MW
    AUTH_MW --> LOC_H
    AUTH_MW --> ATT_H
    AUTH_MW -->|"Admin MW"| ADMIN_MW
    ADMIN_MW --> ADMIN_H
    AUTH_H --> DB_PKG
    ADMIN_H --> DB_PKG
    ATT_H --> DB_PKG
    LOC_H --> DB_PKG
    DB_PKG --> SQLITE
    GIN --> STATIC
    GIN --> SWAGGER
```

---

## 11. Konfiguratsiya (Environment Variables)

| O'zgaruvchi | Default qiymat | Tavsif |
|-------------|---------------|--------|
| `DB_PATH` | `./data/app.db` | SQLite fayl yo'li |
| `JWT_SECRET` | `access-secret-change-in-prod` | Access token uchun secret |
| `REFRESH_SECRET` | `refresh-secret-change-in-prod` | Refresh token uchun secret |
| `SERVER_PORT` | `8080` | Server porti |
| `UPLOAD_DIR` | `./uploads` | Rasm yuklanish papkasi |

---

## 12. Boshlang'ich Ma'lumotlar (Seed)

`cmd/seed/main.go` — bir marta ishga tushiriladi va quyidagilarni yaratadi:

| Ma'lumot | Qiymat |
|----------|--------|
| Admin username | `ikpydev` |
| Admin password | `12345678` |
| Admin email | `ikpydev@gmail.com` |
| Admin phone | `+998993451812` |
| Default location lat | `41.3288231` |
| Default location lng | `69.2752801` |
| Default location radius | `20` metr |

---

## 13. Asosiy Kutubxonalar (Dependencies)

| Kutubxona | Versiya | Maqsad |
|-----------|---------|--------|
| `gin-gonic/gin` | v1.12.0 | HTTP web framework |
| `golang-jwt/jwt/v5` | v5.3.1 | JWT token yaratish va tekshirish |
| `golang.org/x/crypto` | v0.51.0 | bcrypt parol hashlash |
| `modernc.org/sqlite` | v1.50.1 | Pure Go SQLite drayveri |
| `swaggo/gin-swagger` | v1.6.1 | Swagger UI |
| `swaggo/swag` | v1.16.6 | Swagger code generation |

---

## 14. Rollar va Huquqlar

```mermaid
graph LR
    subgraph "👤 Oddiy Foydalanuvchi (is_admin=0)"
        U1["Ro'yxatdan o'tish"]
        U2["Login qilish"]
        U3["Token yangilash"]
        U4["Joylashuvni ko'rish"]
        U5["Check-in"]
        U6["Check-out"]
    end
    
    subgraph "👑 Admin (is_admin=1)"
        A1["Foydalanuvchilar ro'yxati"]
        A2["Tasdiqlash (approve)"]
        A3["Rad etish (reject)"]
        A4["Kunlik hisobot"]
        A5["+ Barcha oddiy huquqlar"]
    end
```

---

## 15. Xato Kodlari

| HTTP Kod | Ma'no | Qachon ishlatiladi |
|----------|-------|---------------------|
| 200 | OK | Muvaffaqiyatli so'rov |
| 201 | Created | Ro'yxatdan o'tish muvaffaqiyatli |
| 400 | Bad Request | Maydonlar to'liq emas yoki noto'g'ri |
| 401 | Unauthorized | Token yo'q, noto'g'ri yoki muddati o'tgan |
| 403 | Forbidden | Hisob tasdiqlanmagan yoki admin huquqi yo'q |
| 404 | Not Found | Resurs topilmadi |
| 409 | Conflict | Takroriy check-in/check-out |
| 500 | Server Error | Ichki xatolik |

---

## 16. Fayl va Komponent Havolalari

| Fayl | Tavsif |
|------|--------|
| [main.go](file:///Users/ikpydev/back/ikrombek-backend/main.go) | Dastur kirish nuqtasi |
| [config/config.go](file:///Users/ikpydev/back/ikrombek-backend/config/config.go) | Environment sozlamalari |
| [db/db.go](file:///Users/ikpydev/back/ikrombek-backend/db/db.go) | DB ulanish va migratsiya |
| [models/user.go](file:///Users/ikpydev/back/ikrombek-backend/models/user.go) | User modeli |
| [models/attendance.go](file:///Users/ikpydev/back/ikrombek-backend/models/attendance.go) | Attendance modeli |
| [models/location.go](file:///Users/ikpydev/back/ikrombek-backend/models/location.go) | Location modeli |
| [handlers/auth.go](file:///Users/ikpydev/back/ikrombek-backend/handlers/auth.go) | Register, Login, Refresh |
| [handlers/admin.go](file:///Users/ikpydev/back/ikrombek-backend/handlers/admin.go) | Admin boshqaruvi |
| [handlers/attendance.go](file:///Users/ikpydev/back/ikrombek-backend/handlers/attendance.go) | Check-in, Check-out, Daily report |
| [handlers/location.go](file:///Users/ikpydev/back/ikrombek-backend/handlers/location.go) | Joylashuv + bugungi davomat |
| [middleware/auth.go](file:///Users/ikpydev/back/ikrombek-backend/middleware/auth.go) | JWT va Admin tekshiruvlari |
| [routes/routes.go](file:///Users/ikpydev/back/ikrombek-backend/routes/routes.go) | Barcha marshrutlar |
| [cmd/seed/main.go](file:///Users/ikpydev/back/ikrombek-backend/cmd/seed/main.go) | Boshlang'ich ma'lumotlar |
| [API_DOCS.md](file:///Users/ikpydev/back/ikrombek-backend/API_DOCS.md) | API hujjatlari (o'zbekcha) |

---

## 17. Request/Response Namunalari

### Register
```
POST /api/auth/register
Content-Type: multipart/form-data

username=ali&password=secret123&phone=+998901234567&email=ali@mail.com&photo=<file>

→ 201: {"message": "registered, waiting for admin approval"}
```

### Login
```
POST /api/auth/login
Content-Type: application/json

{"username": "ali", "password": "secret123"}

→ 200: {"access_token": "eyJ...", "refresh_token": "eyJ..."}
```

### Location
```
GET /api/location
Authorization: Bearer eyJ...

→ 200: {
    "user": {"id": 2, "photo_url": "/uploads/ali_20260521.jpg"},
    "location": {"lat": 41.328, "lng": 69.275, "radius_meters": 20},
    "attendance": {"check_in": "2026-05-21T08:30:00Z", "check_out": null}
}
```

### Check-in
```
POST /api/attendance/checkin
Authorization: Bearer eyJ...

→ 200: {"message": "checked in", "time": "2026-05-21T08:30:00Z"}
```

### Daily Report (Admin)
```
GET /api/attendance/daily?date=2026-05-21
Authorization: Bearer eyJ... (admin token)

→ 200: [
    {"user_id": 2, "username": "ali", "photo_url": "...", "date": "2026-05-21", "check_in": "08:30:00", "check_out": "17:00:00"},
    {"user_id": 3, "username": "vali", "photo_url": "...", "date": "2026-05-21", "check_in": null, "check_out": null}
]
```
