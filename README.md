# ภาษีของฉัน — ระบบบันทึกรายรับ-รายจ่ายและวางแผนภาษีบุคคลธรรมดา

ระบบเต็มรูปแบบสำหรับบันทึกรายรับ-รายจ่าย คำนวณภาษีเงินได้บุคคลธรรมดาแบบ real-time
พร้อมจำลองแผนภาษี (What-If), ตรวจสอบเพดานลดหย่อน, OCR สแกนสลิป, และเตรียมข้อมูลยื่นแบบ
ภ.ง.ด.90/91

**Stack:** React (Vite) + Go (net/http, stdlib-first) + PostgreSQL

---

## 1. โครงสร้างโปรเจกต์

```
thaitax-app/
├── backend/                  # Go API server
│   ├── cmd/server/main.go    # entrypoint
│   ├── internal/
│   │   ├── auth/             # PBKDF2 password hashing + JWT
│   │   ├── config/           # env var loading
│   │   ├── db/                # PostgreSQL connection pool
│   │   ├── handlers/          # HTTP handlers (1 file per feature area)
│   │   ├── httpx/             # JSON response helpers
│   │   ├── middleware/        # auth/logging/recover middleware
│   │   ├── models/            # shared structs
│   │   ├── ocr/               # Google Vision / Mock OCR providers
│   │   └── taxengine/         # pure tax calculation logic (unit tested)
│   ├── migrations/001_init_schema.sql
│   ├── Dockerfile
│   └── .env.example
├── frontend/                  # React + Vite + Tailwind SPA
│   ├── src/
│   │   ├── api/                # axios client + endpoint wrappers
│   │   ├── components/         # Layout, BracketStaircase, UI primitives
│   │   ├── context/             # Auth / Theme / TaxYear contexts
│   │   ├── pages/                # Dashboard, Transactions, Wallets, Deductions,
│   │   │                          # TaxCalculator, Export, Settings, Login, Register
│   │   └── utils/format.js
│   ├── Dockerfile
│   ├── nginx.conf
│   └── .env.example
└── docker-compose.yml          # postgres + backend + frontend, one command up
```

---

## 2. เริ่มต้นใช้งานแบบเร็วที่สุด (Docker Compose)

```bash
docker compose up --build
```

- Frontend: http://localhost:5173
- Backend API: http://localhost:8080/api
- PostgreSQL: localhost:5432 (user/pass: postgres/postgres, db: thaitax)

`docker-compose.yml` จะรัน migration SQL อัตโนมัติผ่าน Postgres image's
`docker-entrypoint-initdb.d` mechanism (เฉพาะตอนสร้าง volume ใหม่ครั้งแรก)

---

## 3. รันแบบแยก (Development)

### Backend

```bash
cd backend
cp .env.example .env        # แก้ค่าตามต้องการ
createdb thaitax             # หรือใช้ docker run postgres แยก
psql thaitax < migrations/001_init_schema.sql
go run ./cmd/server
```

Backend ใช้ PostgreSQL driver `lib/pq`, router `go-chi`, JWT `golang-jwt/jwt/v5`,
และ **hashing รหัสผ่านด้วย PBKDF2-HMAC-SHA256 ที่เขียนขึ้นจาก Go standard library เอง**
(แทน `golang.org/x/crypto/bcrypt`) เพื่อไม่ต้องพึ่งพา module ภายนอกที่บางเครือข่ายองค์กรบล็อกไว้
ความปลอดภัยเทียบเท่ากันเมื่อใช้ iteration count สูง (210,000 รอบ) ตามที่ตั้งค่าไว้

### Frontend

```bash
cd frontend
cp .env.example .env         # ตั้งค่า VITE_API_URL ให้ตรงกับ backend
npm install
npm run dev
```

---

## 4. ตัวแปรแวดล้อมสำคัญ (Backend)

| ตัวแปร | คำอธิบาย | ค่าเริ่มต้น |
|---|---|---|
| `DATABASE_URL` | connection string ของ PostgreSQL | `postgres://postgres:postgres@localhost:5432/thaitax?sslmode=disable` |
| `JWT_SECRET` | secret สำหรับเซ็น JWT — **ต้องเปลี่ยนใน production** | `dev-secret-change-me-in-production` |
| `OCR_PROVIDER` | `mock` หรือ `google_vision` | `mock` |
| `GOOGLE_VISION_API_KEY` | API key ของ Google Cloud Vision (จำเป็นถ้าใช้ `google_vision`) | ว่าง |
| `UPLOAD_DIR` | โฟลเดอร์เก็บไฟล์สลิปที่อัปโหลด | `./uploads` |
| `ALLOWED_ORIGINS` | โดเมน frontend ที่อนุญาต CORS (คั่นด้วย `,`) | `http://localhost:5173` |

### ตั้งค่า OCR สแกนสลิปจริง (Google Cloud Vision)

1. สร้างโปรเจกต์ใน Google Cloud Console → เปิดใช้งาน **Cloud Vision API**
2. สร้าง API key แล้วจำกัดสิทธิ์ให้ใช้ได้เฉพาะ Vision API
3. ตั้งค่า `OCR_PROVIDER=google_vision` และ `GOOGLE_VISION_API_KEY=<your-key>`
4. ระบบจะเรียก `DOCUMENT_TEXT_DETECTION` แล้วดึงยอดเงิน/วันที่/ชื่อร้านด้วย regex heuristics
   (ดูที่ `backend/internal/ocr/ocr.go` — ปรับ regex เพิ่มได้ตามรูปแบบสลิปที่พบบ่อยในธุรกิจของคุณ)

ถ้าไม่ตั้งค่า API key ระบบจะ fallback เป็น Mock provider โดยอัตโนมัติ (อัปโหลดไฟล์สำเร็จ
แต่ต้องกรอกจำนวนเงิน/วันที่เอง) เพื่อให้รันทดสอบระบบได้แม้ไม่มี API key

---

## 5. การแมปฟีเจอร์กับโค้ด

| ฟีเจอร์ตาม spec | Backend | Frontend |
|---|---|---|
| บันทึกรายรับ-รายจ่าย + Recurring | `handlers/transactions.go`, `handlers/recurring.go` | `pages/Transactions.jsx`, `pages/Settings.jsx` |
| Auto-categorization ตามมาตรา 40(1)-40(8) | `migrations` (income_categories), `taxengine/engine.go` | `pages/Transactions.jsx` (dropdown มาตรา 40) |
| คลังหลักฐาน + OCR สแกนสลิป | `handlers/receipts.go`, `internal/ocr` | แนบไฟล์ในฟอร์มบันทึกรายการ |
| Multi-Wallet | `handlers/wallets.go` | `pages/Wallets.jsx` |
| Tax Calculator real-time | `handlers/tax.go` (`Calculate`) | `pages/TaxCalculator.jsx`, `pages/Dashboard.jsx` |
| Deduction Tracker | `handlers/deductions.go` | `pages/Deductions.jsx` |
| Limit Validation (เพดานลดหย่อน) | `taxengine.ValidateDeductionLimits/ClampDeductionsToLimits` | แจ้งเตือนใน `pages/Deductions.jsx` |
| What-If Analysis | `handlers/tax.go` (`WhatIf`) | `pages/TaxCalculator.jsx` (ฝั่งขวา) |
| Interactive Dashboard | `handlers/dashboard.go` | `pages/Dashboard.jsx` (recharts + บันไดขั้นภาษี) |
| Tax Bracket Alert | `handlers/tax.go` (`BracketAlert`) | แบนเนอร์เตือนบน Dashboard |
| Tax Filing Export (ภ.ง.ด.90/91) | `handlers/export.go` | `pages/Export.jsx` |
| Multi-Year History | `tax_year` column + index, `dashboard.go` trend query | Year switcher บน topbar ทุกหน้า |
| Responsive & Dark Mode | Tailwind `dark:` classes ทั้งระบบ | `context/ThemeContext.jsx` |

---

## 6. การทดสอบ

Tax engine (ตรรกะคำนวณภาษีทั้งหมด) เป็น pure function แยกออกมาต่างหาก และมี unit test ครอบคลุม:

```bash
cd backend
go test ./internal/taxengine/... -v
```

---

## 7. ข้อควรทราบ / ข้อจำกัดของ MVP นี้

- **ภ.ง.ด. PDF จริง**: ตอนนี้ export เป็น JSON/CSV ที่มีตัวเลขครบตามโครงสร้างฟอร์ม
  แต่ยังไม่ได้ jenerate เป็น PDF ที่ตรง layout ทางการของกรมสรรพากร 100% — โครงสร้างข้อมูลพร้อม
  ต่อยอดสร้าง PDF ได้ทันที (เช่นด้วย `gofpdf` หรือ headless Chrome print-to-PDF ฝั่ง frontend)
- **หักค่าใช้จ่ายแบบตามจริง (actual expense)** สำหรับเงินได้ประเภท 40(5)-40(8) ที่เลือกหักตามจริง:
  ระบบปัจจุบันคำนวณเฉพาะแบบเหมาจ่ายอัตโนมัติ ส่วนบันทึกค่าใช้จ่ายจริงแยกตามธุรกิจสามารถต่อยอด
  จากรายจ่ายที่บันทึกไว้แล้วในระบบ (ผูก wallet ธุรกิจแยกต่างหาก) แล้วเพิ่ม endpoint เปรียบเทียบได้
- **OCR**: ความแม่นยำขึ้นกับคุณภาพภาพและรูปแบบสลิป ควรให้ผู้ใช้ตรวจสอบตัวเลขที่ระบบกรอกให้เสมอ
  ก่อนบันทึกจริง (ระบบออกแบบมาให้แก้ไขได้ก่อนกดบันทึก)
- **Recurring transactions**: endpoint `/api/recurring/run-due` ต้องถูกเรียกโดย scheduler ภายนอก
  (cron job / cloud scheduler) วันละครั้ง เพื่อ materialize รายการที่ครบกำหนดอัตโนมัติ
