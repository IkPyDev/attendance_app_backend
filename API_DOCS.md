# API Documentation

**Base URL:** `http://your-server:8080/api`  
**Content-Type:** `application/json` (fayl yuborishda `multipart/form-data`)  
**Vaqt formati:** `2006-01-02T15:04:05Z` (UTC, ISO 8601)

---

## Autentifikatsiya

Himoyalangan endpointlar uchun har bir requestda header qo'shilishi shart:

```
Authorization: Bearer <access_token>
```

---

## 1. AUTH

### POST /auth/register

Yangi foydalanuvchi ro'yxatdan o'tadi. Ro'yxatdan o'tgandan keyin admin tasdiqlashini kutadi.

**Request:** `multipart/form-data`

| Maydon    | Tur    | Majburiy | Tavsif               |
|-----------|--------|----------|----------------------|
| username  | string | Ha       | Login uchun username |
| password  | string | Ha       | Parol                |
| phone     | string | Ha       | Telefon raqam        |
| email     | string | Ha       | Email manzil         |
| photo     | file   | Ha       | Profil rasmi (jpg/png) |

**201 Created:**
```json
{
  "message": "registered, waiting for admin approval"
}
```

**400 Bad Request** — maydon(lar) bo'sh yoki rasm yuborilmagan:
```json
{
  "error": "all fields required"
}
```
```json
{
  "error": "photo required"
}
```

**400 Bad Request** — username yoki email allaqachon mavjud:
```json
{
  "error": "username or email already exists"
}
```

---

### POST /auth/login

Foydalanuvchi login qiladi. Faqat admin tomonidan **approved** qilingan userlar kirishi mumkin.

**Request:** `application/json`
```json
{
  "username": "ikrombek",
  "password": "pass123"
}
```

**200 OK:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

> `access_token` — 15 daqiqa amal qiladi  
> `refresh_token` — 7 kun amal qiladi

**401 Unauthorized** — username yoki parol noto'g'ri:
```json
{
  "error": "invalid credentials"
}
```

**403 Forbidden** — hisob hali tasdiqlanmagan (pending yoki rejected):
```json
{
  "error": "account not approved yet"
}
```

---

### POST /auth/refresh

`access_token` muddati o'tganda yangi token olish.

**Request:** `application/json`
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**200 OK:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**401 Unauthorized** — refresh token yaroqsiz yoki muddati o'tgan:
```json
{
  "error": "invalid refresh token"
}
```

---

## 2. LOKATSIYA

### GET /location

`Authorization` header talab qilinadi.

Ushbu endpoint quyidagilarni bir vaqtda qaytaradi:
- Foydalanuvchining profil rasmi URL'i
- Ruxsat etilgan joy (lat, lng, radius)
- Bugungi kirish/chiqish vaqtlari

**Request:** body yo'q

**200 OK:**
```json
{
  "user": {
    "id": 2,
    "photo_url": "/uploads/ikrombek_20260521134901.jpg"
  },
  "location": {
    "lat": 41.3288231,
    "lng": 69.2752801,
    "radius_meters": 20
  },
  "attendance": {
    "check_in": "2026-05-21T08:30:00Z",
    "check_out": null
  }
}
```

**Attendance holatlari:**

| check_in | check_out | Holat |
|----------|-----------|-------|
| `null`   | `null`    | Hali kelmagan |
| `"..."`  | `null`    | Kelgan, hali ketmagan |
| `"..."`  | `"..."`   | Kelgan ham, ketgan ham |

**Rasm URL'ni ishlatish:**
```
http://your-server:8080/uploads/ikrombek_20260521134901.jpg
```
`photo_url` oldiga base URL qo'shiladi.

**401 Unauthorized** — token yo'q yoki noto'g'ri:
```json
{
  "error": "token required"
}
```

**404 Not Found** — admin lokatsiya sozlamagan:
```json
{
  "error": "location not configured"
}
```

---

## 3. DAVOMAT (ATTENDANCE)

### POST /attendance/checkin

`Authorization` header talab qilinadi.

Foydalanuvchi kelganini qayd etadi. Bir kunda faqat bir marta bajarilishi mumkin.

**Request:** body yo'q

**200 OK:**
```json
{
  "message": "checked in",
  "time": "2026-05-21T08:30:00Z"
}
```

**409 Conflict** — bugun allaqachon kirgan:
```json
{
  "error": "already checked in today"
}
```

---

### POST /attendance/checkout

`Authorization` header talab qilinadi.

Foydalanuvchi ketganini qayd etadi. Avval `checkin` bo'lishi shart.

**Request:** body yo'q

**200 OK:**
```json
{
  "message": "checked out",
  "time": "2026-05-21T17:00:00Z"
}
```

**400 Bad Request** — hali kirgan emas:
```json
{
  "error": "not checked in yet"
}
```

**409 Conflict** — bugun allaqachon chiqqan:
```json
{
  "error": "already checked out today"
}
```

---

## 4. ADMIN (faqat admin tokenida ishlaydi)

> Admin bo'lmagan token bilan bu endpointlarga murojaat qilinsa **403 Forbidden** qaytadi.

---

### GET /admin/users

Foydalanuvchilar ro'yxatini statusga qarab filterlaydi.

**Query parameter:**

| Parametr | Tur    | Default   | Qiymatlar                        |
|----------|--------|-----------|----------------------------------|
| status   | string | `pending` | `pending`, `approved`, `rejected` |

**Misol:** `/api/admin/users?status=pending`

**200 OK:**
```json
[
  {
    "id": 2,
    "username": "ikrombek",
    "phone": "+998901234567",
    "email": "ikrombek@test.com",
    "photo_url": "/uploads/ikrombek_20260521134901.jpg",
    "status": "pending",
    "created_at": "2026-05-21T08:49:01Z"
  }
]
```

Agar ro'yxat bo'sh bo'lsa:
```json
[]
```

---

### POST /admin/approve/:id

Foydalanuvchini tasdiqlaydi. Shundan keyin u login qila oladi.

**Misol:** `POST /api/admin/approve/2`

**200 OK:**
```json
{
  "message": "user approved"
}
```

**404 Not Found:**
```json
{
  "error": "user not found"
}
```

---

### POST /admin/reject/:id

Foydalanuvchini rad etadi.

**Misol:** `POST /api/admin/reject/2`

**200 OK:**
```json
{
  "message": "user rejected"
}
```

**404 Not Found:**
```json
{
  "error": "user not found"
}
```

---

### GET /attendance/daily

`Authorization` header talab qilinadi (faqat admin).

Barcha approved userlarning kunlik davomat hisobotini qaytaradi.

**Query parameter:**

| Parametr | Tur    | Default    | Format       |
|----------|--------|------------|--------------|
| date     | string | bugungi kun | `YYYY-MM-DD` |

**Misol:** `/api/attendance/daily?date=2026-05-21`

**200 OK:**
```json
[
  {
    "user_id": 2,
    "username": "ikrombek",
    "photo_url": "/uploads/ikrombek_20260521134901.jpg",
    "date": "2026-05-21",
    "check_in": "2026-05-21 08:30:00",
    "check_out": "2026-05-21 17:00:00"
  },
  {
    "user_id": 3,
    "username": "alibek",
    "photo_url": "/uploads/alibek_20260520101010.jpg",
    "date": "2026-05-21",
    "check_in": "2026-05-21 09:15:00",
    "check_out": null
  },
  {
    "user_id": 4,
    "username": "sarvar",
    "photo_url": "/uploads/sarvar_20260519090909.jpg",
    "date": "2026-05-21",
    "check_in": null,
    "check_out": null
  }
]
```

---

## Umumiy xato holatlari

| HTTP kodi | Ma'no | Sabab |
|-----------|-------|-------|
| 400 | Bad Request | Maydon(lar) to'ldirilmagan yoki noto'g'ri |
| 401 | Unauthorized | Token yo'q, noto'g'ri yoki muddati o'tgan |
| 403 | Forbidden | Hisob tasdiqlanmagan yoki admin huquqi yo'q |
| 404 | Not Found | So'ralgan resurs topilmadi |
| 409 | Conflict | Allaqachon mavjud (checkin/checkout takrorlash) |
| 500 | Server Error | Ichki xatolik |

**Xato javobi formati (har doim):**
```json
{
  "error": "xato tavsifi"
}
```

---

## Token boshqaruvi (mobile logikasi)

```
1. Login → access_token (15 min) + refresh_token (7 kun) saqlash
2. Har bir requestda: Authorization: Bearer <access_token>
3. 401 kelsa → POST /auth/refresh → yangi access_token olish
4. Refresh ham 401 bersa → login sahifasiga qaytarish
```

---

## Swagger UI

Barcha endpointlarni brauzerdan sinab ko'rish uchun:
```
http://your-server:8080/swagger/index.html
```
