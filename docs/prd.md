# PRD: Fitur Plan, Subscription & Upgrade Akun — Lavendera API

> **Status:** Draft  
> **Tanggal:** 19 Desember 2026  
> **Target Sistem:** Lavendera API (`/api/v1`)  
> **Arsitektur:** Multi-Tenant SaaS (Go + Gin + GORM + PostgreSQL + Wire)

---

## 1. Ringkasan Eksekutif

### 1.1 Latar Belakang
Lavendera API adalah backend SaaS multi-tenant untuk manajemen operasional laundry. Saat ini seluruh tenant yang mendaftar mendapatkan akses penuh terhadap semua fitur tanpa batasan kuota maupun pembedaan paket layanan. Untuk mendukung model bisnis SaaS (*freemium* / *tiered subscription*), diperlukan sistem **Plan & Upgrade Akun** yang mengatur akses fitur premium dan batasan kuota resource secara terstruktur.

### 1.2 Tujuan
1. Menyediakan paket layanan berjenjang (`FREE`, `PRO`, `ENTERPRISE`) yang melekat pada entitas **Tenant**.
2. Membatasi akses fitur premium melalui *feature gating* dan batasan jumlah resource melalui *quota enforcement*.
3. Menyediakan alur upgrade paket, pembuatan tagihan (*invoice*), serta aktivasi otomatis melalui webhook payment gateway.
4. Memberikan informasi status paket dan sisa kuota secara transparan kepada tenant (`ADMIN` & `STAFF`).

### 1.3 Prinsip Desain Utama
- **Tenant-Level Subscription:** Langganan terikat pada `tenant_id` (bukan per `user_id`). Seluruh `ADMIN` dan `STAFF` di bawah satu tenant berbagi kuota dan hak akses fitur yang sama.
- **Database-Driven Configuration:** Konfigurasi fitur (`features`) dan batas kuota (`limits`) disimpan di database (`plans`), bukan di-hardcode di kode aplikasi.
- **Real-time Enforcement:** Status plan tidak hanya mengandalkan klaim JWT (karena token lama tidak langsung berubah saat upgrade atau expired), melainkan dicek dari database/cache berdasarkan `tenant_id`.

---

## 2. Aktor & Hak Akses

| Aktor | Peran Terkait Fitur Plan |
| :--- | :--- |
| **Admin Tenant (`ADMIN`)** | Melihat daftar paket, melihat status & kuota langganan, melakukan upgrade paket, melihat riwayat invoice, membatalkan perpanjangan otomatis. |
| **Staff Tenant (`STAFF`)** | Melihat informasi paket & status fitur saat ini (read-only), serta terkena dampak pembatasan fitur/kuota saat operasional. |
| **Customer Publik** | Terdampak secara tidak langsung pada endpoint publik (`POST /api/v1/public/orders`) apabila tenant tempat outlet berada tidak memiliki akses fitur `public_order`. |
| **Payment Gateway** | Mengirimkan notifikasi status pembayaran (*webhook*) untuk aktivasi/perpanjangan paket secara otomatis. |

---

## 3. Tiering & Matriks Fitur (Free vs Premium)

Pembatasan dibagi menjadi dua jenis:
1. **Quota Limits:** Batasan jumlah data yang dapat dibuat oleh tenant.
2. **Feature Gating:** Akses boolean (`true`/`false`) terhadap modul atau endpoint tertentu.

### 3.1 Matriks Paket & Harga

| Kategori | Fitur / Resource | `FREE` (Starter) | `PRO` (Business) | `ENTERPRISE` |
| :--- | :--- | :---: | :---: | :---: |
| **Harga** | Bulanan (`MONTHLY`) | **Rp 0** | **Rp 99.000 / bln** | **Rp 249.000 / bln** |
| | Tahunan (`YEARLY`) *(hemat ~2 bln)* | **Rp 0** | **Rp 990.000 / thn** | **Rp 2.490.000 / thn** |
| **Kuota** | Maksimal Outlet (`/api/v1/outlets`) | `1` | `5` | Unlimited (`-1`) |
| | Maksimal Staff (`/api/v1/users`) | `2` | `15` | Unlimited (`-1`) |
| | Maksimal Layanan (`/api/v1/services`) | `15` | Unlimited (`-1`) | Unlimited (`-1`) |
| | Maksimal Order per Bulan (`/api/v1/orders`) | `200` | Unlimited (`-1`) | Unlimited (`-1`) |
| **Pembayaran** | Pembayaran Tunai (`cash-payment`) | Ya | Ya | Ya |
| | Outlet Payment Methods (`qris` / `bank_transfer`) | Tidak | Ya | Ya |
| **Operasional** | Order Kasir & Customer Management | Ya | Ya | Ya |
| | Manajemen Diskon (`/api/v1/discounts`) | Tidak | Ya | Ya |
| | Public Self-Order (`POST /api/v1/public/orders`) | Tidak | Ya | Ya |
| | Public Order Tracking (`/public/orders/track/:token`) | Ya | Ya | Ya |
| **Analitik** | Dashboard Statistik (`/api/v1/dashboard`) | Ya (Terbatas 7 hari) | Ya (Full) | Ya (Full) |
| | Laporan Keuangan (`/api/v1/reports/financial`) | Tidak | Ya | Ya |
| | Export Laporan (PDF/Excel) *(roadmap)* | Tidak | Ya | Ya |
| **Keamanan & Otomasi** | Audit Logs *(model sudah tersedia)* | Tidak | Tidak | Ya |
| | Notifikasi WA/Email Otomatis *(model sudah tersedia)* | Tidak | Ya | Ya |

> **Catatan:** Nilai `-1` pada kuota merepresentasikan *unlimited*. Tenant baru otomatis mendapatkan **Free Trial `PRO` selama 14 hari** saat registrasi sebelum turun ke paket `FREE` jika belum melakukan upgrade.

---

## 4. Kebutuhan Fungsional (Functional Requirements)

### FR-1: Inisialisasi Plan Saat Registrasi Tenant
- Ketika tenant baru mendaftar melalui `POST /api/v1/auth/register`, sistem wajib membuatkan record `subscriptions` awal dalam satu transaksi database bersama pembuatan `Tenant` dan `User` admin pertama.
- Paket awal dapat berupa `FREE` (aktif selamanya) atau `TRIAL` (misal akses `PRO` selama 14 hari sebelum otomatis turun ke `FREE`).

### FR-2: Melihat Daftar Plan & Status Langganan
- Endpoint publik/terautentikasi untuk melihat daftar plan aktif beserta harga (`monthly` / `yearly`), daftar fitur, dan batas kuota.
- Endpoint terautentikasi bagi tenant untuk melihat paket yang sedang aktif, status (`TRIAL`, `ACTIVE`, `PAST_DUE`, `CANCELED`, `EXPIRED`), periode berlaku, dan ringkasan pemakaian kuota saat ini (misal: `outlets_used: 1, outlets_limit: 1`).

### FR-3: Proses Upgrade & Pembayaran
- Hanya `ADMIN` yang dapat mengajukan upgrade paket (`POST /api/v1/subscription/upgrade`) dengan memilih `plan_code` dan `billing_cycle` (`MONTHLY` / `YEARLY`).
- Sistem membuat record pada `subscription_invoices` dengan status `PENDING`, menghitung nominal tagihan, dan menghasilkan `payment_url` melalui **Midtrans (Snap API)** (mendukung QRIS, Virtual Account, dan e-Wallet) yang diabstraksikan di balik interface `PaymentGateway` agar mudah ditambah/ganti ke Xendit di masa depan.
- Jika tenant sudah memiliki invoice `PENDING` untuk target plan dan siklus yang sama, sistem dapat mengembalikan invoice yang masih berlaku atau membatalkan yang lama sesuai kebijakan.

### FR-4: Webhook & Aktivasi Otomatis
- Endpoint webhook menerima notifikasi pembayaran dari payment gateway.
- Sistem wajib memverifikasi *signature* webhook sebelum memproses payload.
- Jika pembayaran valid dan berstatus `PAID`:
  - Ubah status invoice menjadi `PAID` dan catat `paid_at`.
  - Perbarui `subscriptions` tenant ke `plan_id` baru, set `status = ACTIVE`, dan perbarui `current_period_start` serta `current_period_end`.
  - Invalidate cache subscription tenant (jika menggunakan cache).

### FR-5: Pembatalan & Perpanjangan
- `ADMIN` dapat membatalkan perpanjangan langganan (`POST /api/v1/subscription/cancel`).
- Status berubah menjadi `CANCELED` (atau `cancel_at_period_end = true`), namun fitur premium tetap dapat diakses hingga `current_period_end` berakhir.

### FR-6: Feature Gating & Quota Enforcement
- **Feature Gating:** Middleware `RequireFeature(featureKey)` memblokir akses ke endpoint premium jika fitur tidak aktif pada plan tenant saat ini, dengan mengembalikan HTTP `403 Forbidden`.
- **Quota Enforcement:** Service layer pada modul `outlet`, `user`, `service`, dan `order` wajib mengecek jumlah resource aktif milik `tenant_id` sebelum membuat data baru. Jika melebihi batas kuota, proses ditolak dengan HTTP `403 Forbidden`.
- **Public Order Check:** Pada `POST /api/v1/public/orders` (tanpa JWT), sistem mengambil `tenant_id` dari `outlet_id` terkait, lalu memvalidasi apakah tenant tersebut memiliki fitur `public_order` dan belum melewati batas `max_orders_monthly`.

---

## 5. Desain Arsitektur & Database

### 5.1 Skema Tabel Baru (PostgreSQL)

```sql
-- 1. Master Plan
CREATE TABLE plans (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) NOT NULL UNIQUE,        -- 'FREE', 'PRO', 'ENTERPRISE'
    name VARCHAR(100) NOT NULL,
    description TEXT,
    price_monthly BIGINT NOT NULL DEFAULT 0, -- dalam satuan terkecil (IDR)
    price_yearly BIGINT NOT NULL DEFAULT 0,
    limits JSONB NOT NULL DEFAULT '{}'::jsonb,
    features JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 2. Subscription per Tenant
CREATE TABLE subscriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    plan_id UUID NOT NULL REFERENCES plans(id),
    status VARCHAR(30) NOT NULL,             -- 'TRIAL', 'ACTIVE', 'PAST_DUE', 'CANCELED', 'EXPIRED'
    billing_cycle VARCHAR(20) NOT NULL,      -- 'MONTHLY', 'YEARLY'
    current_period_start TIMESTAMPTZ NOT NULL,
    current_period_end TIMESTAMPTZ NOT NULL,
    canceled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT unique_tenant_subscription UNIQUE (tenant_id)
);

-- 3. Riwayat Invoice Pembayaran Subscription
CREATE TABLE subscription_invoices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    subscription_id UUID NOT NULL REFERENCES subscriptions(id),
    target_plan_id UUID NOT NULL REFERENCES plans(id),
    invoice_number VARCHAR(100) NOT NULL UNIQUE,
    billing_cycle VARCHAR(20) NOT NULL,
    amount BIGINT NOT NULL,
    status VARCHAR(30) NOT NULL,             -- 'PENDING', 'PAID', 'FAILED', 'EXPIRED'
    payment_gateway VARCHAR(50),
    external_id VARCHAR(150),
    payment_url TEXT,
    paid_at TIMESTAMPTZ,
    expired_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
```

### 5.2 Struktur Modul Baru (`internal/subscription/`)
Mengikuti pola modular monolith yang sudah ada di proyek:

```text
internal/
├── models/
│   ├── plan.go
│   ├── subscription.go
│   └── subscription_invoice.go
├── shared/
│   └── middleware/
│       └── plan_middleware.go      # RequireFeature(featureKey)
└── subscription/
    ├── controller/
    ├── dto/
    ├── repository/
    ├── routes/
    ├── service/
    └── wire.go
```

### 5.3 Pemasangan Middleware di `internal/app/routes.go`
Contoh route yang dilindungi `RequireFeature`:
- `GET /api/v1/reports/financial` → `middleware.RequireFeature("financial_report")`
- `POST|PATCH|DELETE /api/v1/discounts/*` → `middleware.RequireFeature("discounts")`
- `POST|PATCH|DELETE /api/v1/outlets/:id/payment-methods/*` → `middleware.RequireFeature("outlet_payment_method")`

---

## 6. Kontrak API (Draft)

Mengikuti konvensi format respons di `docs/API.md`:

### 6.1 Daftar Endpoint Baru

| Method | Path | Role | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/plans` | Public / Auth | Mendapatkan daftar plan aktif |
| `GET` | `/api/v1/subscription` | `ADMIN, STAFF` | Mendapatkan detail plan aktif & penggunaan kuota tenant |
| `POST` | `/api/v1/subscription/upgrade` | `ADMIN` | Membuat request upgrade & invoice pembayaran |
| `GET` | `/api/v1/subscription/invoices` | `ADMIN` | Mendapatkan riwayat tagihan tenant (paginated) |
| `POST` | `/api/v1/subscription/cancel` | `ADMIN` | Membatalkan perpanjangan langganan |
| `POST` | `/api/v1/webhooks/subscription-payment` | Public (Signed) | Callback pembayaran dari Payment Gateway |

### 6.2 Contoh Payload

#### `GET /api/v1/subscription` — Response `200 OK`
```json
{
  "status": 200,
  "message": "success",
  "success": true,
  "data": {
    "plan": {
      "code": "PRO",
      "name": "Pro Business",
      "limits": {
        "max_outlets": 5,
        "max_users": 15,
        "max_services": -1,
        "max_orders_monthly": -1
      },
      "features": {
        "financial_report": true,
        "discounts": true,
        "public_order": true,
        "outlet_payment_method": true,
        "audit_logs": false
      }
    },
    "status": "ACTIVE",
    "billing_cycle": "MONTHLY",
    "current_period_start": "2026-12-01T00:00:00Z",
    "current_period_end": "2027-01-01T00:00:00Z",
    "usage": {
      "outlets": 2,
      "users": 5,
      "services": 18,
      "orders_this_month": 142
    }
  }
}
```

#### `POST /api/v1/subscription/upgrade` — Request
```json
{
  "plan_code": "PRO",
  "billing_cycle": "MONTHLY"
}
```

#### `POST /api/v1/subscription/upgrade` — Response `201 Created`
```json
{
  "status": 201,
  "message": "invoice created",
  "success": true,
  "data": {
    "invoice_number": "INV-SUB-20261219-0001",
    "target_plan": "PRO",
    "billing_cycle": "MONTHLY",
    "amount": 99000,
    "status": "PENDING",
    "payment_url": "https://checkout.payment-gateway.example/...",
    "expired_at": "2026-12-20T09:13:35Z"
  }
}
```

#### Error Enforcement — Response `403 Forbidden`
Digunakan saat fitur terkunci atau kuota tercapai agar client/frontend dapat menampilkan UI upgrade dengan tepat:
```json
{
  "status": 403,
  "message": "Fitur ini hanya tersedia pada paket PRO ke atas",
  "success": false,
  "error": {
    "code": "FEATURE_LOCKED",
    "feature": "financial_report",
    "current_plan": "FREE"
  }
}
```
```json
{
  "status": 403,
  "message": "Batas maksimal outlet (1) pada paket FREE telah tercapai",
  "success": false,
  "error": {
    "code": "PLAN_LIMIT_REACHED",
    "resource": "outlets",
    "limit": 1,
    "current_usage": 1,
    "current_plan": "FREE"
  }
}
```

---

## 7. Edge Cases & Pertimbangan Teknis

1. **Downgrade / Masa Aktif Habis (Soft-Lock):**
   - Jika tenant memiliki 3 outlet pada paket `PRO` lalu turun ke `FREE` (maks. 1 outlet), sistem **tidak boleh menghapus** data outlet, user, atau layanan yang sudah ada.
   - Data lama tetap dapat dilihat (read-only), namun pembuatan resource baru (`Create`) ditolak selama jumlah resource masih `>= limit` paket aktif.
2. **Idempotency Webhook:**
   - Proses aktivasi pada webhook harus mengecek apakah invoice sudah berstatus `PAID` di dalam transaksi database (`SELECT ... FOR UPDATE`) agar webhook yang terkirim ulang tidak memperpanjang masa aktif dua kali.
3. **Grace Period & Scheduler:**
   - Perlu background job / cron harian untuk mengubah status `ACTIVE` yang melewati `current_period_end` menjadi `PAST_DUE` (misal masa tenggang 3 hari) sebelum menjadi `EXPIRED` / otomatis fallback ke paket `FREE`.
4. **Keamanan & Isolasi:**
   - Seluruh query `subscriptions` dan `subscription_invoices` tetap wajib menggunakan `TenantScope` / filter `tenant_id` dari context JWT.

---

## 8. Rencana Implementasi Bertahap

### Fase 1 — Fondasi Data & Onboarding
- [ ] Buat migration SQL untuk `plans`, `subscriptions`, `subscription_invoices`, serta seeder data awal (`FREE`, `PRO`, `ENTERPRISE`).
- [ ] Buat GORM models di `internal/models/`.
- [ ] Update `auth/service` (`Register`) agar otomatis membuat subscription awal saat tenant mendaftar.

### Fase 2 — Enforcement & Visibility
- [ ] Bangun modul `internal/subscription/` (`GET /plans`, `GET /subscription`).
- [ ] Implementasi `middleware.RequireFeature` dan pasang pada endpoint premium di `internal/app/routes.go`.
- [ ] Tambahkan validasi kuota di `outlet/service`, `user/service`, `service/service`, dan `order/service` (termasuk public order).
- [ ] Daftarkan provider & dependency di Google Wire (`internal/app/wire.go` & `wire_gen.go`).

### Fase 3 — Billing, Payment Gateway & Lifecycle
- [ ] Implementasi `POST /subscription/upgrade`, `GET /subscription/invoices`, dan `POST /subscription/cancel`.
- [ ] Integrasi payment gateway (Midtrans/Xendit) + handler webhook `POST /webhooks/subscription-payment` dengan verifikasi signature.
- [ ] Implementasi cron/job pengecekan subscription kedaluwarsa.
- [ ] Update `docs/API.md` dan tambahkan unit/integration test untuk skenario gating, kuota, dan webhook.
