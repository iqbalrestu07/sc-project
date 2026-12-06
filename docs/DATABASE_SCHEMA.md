# Database Schema Reference

> Referensi lengkap semua tabel di database PostgreSQL untuk project SC-POS.  
> Database: `sc_pos` | Driver: `lib/pq` | Raw SQL (tanpa ORM)

---

## Konvensi Global

| Konvensi                    | Penjelasan                                                                           |
| --------------------------- | ------------------------------------------------------------------------------------ |
| `organization_id`           | Ada di setiap tabel bisnis. Multi-tenant: selalu filter `WHERE organization_id = $n` |
| `deleted_at`                | Soft delete. Data aktif: `WHERE deleted_at IS NULL`                                  |
| `created_by` / `updated_by` | Audit trail. Isi dari `user_id` context (UUID)                                       |
| `id`                        | UUID native PostgreSQL (`UUID PRIMARY KEY DEFAULT gen_random_uuid()`)                |
| `is_active`                 | Beberapa tabel punya flag ini untuk disable tanpa delete                             |

---

## Tabel: `users`

```sql
CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,           -- bcrypt hash
    role        VARCHAR(50)  NOT NULL DEFAULT 'cashier',  -- global role (legacy)
    full_name   VARCHAR(255),
    avatar_url  TEXT,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);
```

**Notes:**

- Role global di JWT: `admin`, `doctor`, `therapist`, `cashier`
- Role efektif per org ada di `organization_members.role`
- Password: bcrypt hash via `golang.org/x/crypto`

---

## Tabel: `organizations`

```sql
CREATE TABLE organizations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(255) NOT NULL,
    slug        VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    logo_url    TEXT,
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_by  UUID,
    updated_by  UUID,
    deleted_at  TIMESTAMP,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `organization_members`

```sql
CREATE TABLE organization_members (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      UUID NOT NULL REFERENCES organizations(id),
    user_id     UUID NOT NULL REFERENCES users(id),
    role        VARCHAR(50) NOT NULL DEFAULT 'cashier',  -- org-level role
    is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
    joined_at   TIMESTAMP   NOT NULL DEFAULT NOW(),
    created_by  UUID,
    updated_by  UUID,
    deleted_at  TIMESTAMP,
    created_at  TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP   NOT NULL DEFAULT NOW(),
    UNIQUE(org_id, user_id)
);
```

---

## Tabel: `permissions`

```sql
CREATE TABLE permissions (
    id          VARCHAR(100) PRIMARY KEY,  -- format: "resource:action"
    resource    VARCHAR(100) NOT NULL,
    action      VARCHAR(100) NOT NULL,
    description TEXT,
    UNIQUE(resource, action)
);
```

**Contoh data:**

```
id               | resource     | action
patients:read    | patients     | read
patients:write   | patients     | write
patients:delete  | patients     | delete
transactions:read| transactions | read
reports:read     | reports      | read
```

---

## Tabel: `role_permissions`

```sql
CREATE TABLE role_permissions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role          VARCHAR(50)  NOT NULL,
    permission_id VARCHAR(100) NOT NULL REFERENCES permissions(id),
    UNIQUE(role, permission_id)
);
```

Default mapping: Admin dapat semua permission, cashier dapat transaksi + pasien + services/products (read).

---

## Tabel: `user_permissions`

```sql
CREATE TABLE user_permissions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID  NOT NULL REFERENCES users(id),
    org_id        UUID  NOT NULL REFERENCES organizations(id),
    permission_id VARCHAR(100) NOT NULL REFERENCES permissions(id),
    granted_by    UUID,
    granted_at    TIMESTAMP    NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, org_id, permission_id)
);
```

**Notes:** Hard DELETE (bukan soft delete) ketika revoke permission.

---

## Tabel: `patients`

```sql
CREATE TABLE patients (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    patient_code       VARCHAR(50)  UNIQUE NOT NULL,  -- format: "PAT-XXXXXXXX"
    full_name          VARCHAR(255) NOT NULL,
    photo_url          TEXT,
    date_of_birth      DATE,                           -- nullable
    gender             VARCHAR(20),
    phone              VARCHAR(50),
    whatsapp           VARCHAR(50),
    email              VARCHAR(255),
    address            TEXT,
    allergy_history    TEXT,
    medical_conditions TEXT,
    skin_type          VARCHAR(100),
    notes              TEXT,
    tags               TEXT[],                         -- pq.Array di Go
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE,
    reminder_opt_in    BOOLEAN      NOT NULL DEFAULT TRUE,
    organization_id    UUID  NOT NULL REFERENCES organizations(id),
    created_by         UUID,
    updated_by         UUID,
    deleted_at         TIMESTAMP,
    created_at         TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMP    NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `service_categories`

```sql
CREATE TABLE service_categories (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
    organization_id UUID  NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `services`

```sql
CREATE TABLE services (
    id                         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                       VARCHAR(255)   NOT NULL,
    category_id                UUID    REFERENCES service_categories(id),
    description                TEXT,
    duration_minutes           INTEGER        NOT NULL DEFAULT 60,
    base_price                 DECIMAL(15,2)  NOT NULL DEFAULT 0,
    doctor_commission_type     VARCHAR(20),   -- "percentage" | "fixed"
    doctor_commission_value    DECIMAL(15,2),
    therapist_commission_type  VARCHAR(20),   -- handling: "percentage" | "fixed"
    therapist_commission_value DECIMAL(15,2),
    doctor_offering_commission_type     VARCHAR(20),   -- optional: "percentage" | "fixed"
    doctor_offering_commission_value    DECIMAL(10,2),
    therapist_offering_commission_type  VARCHAR(20),   -- optional: "percentage" | "fixed"
    therapist_offering_commission_value DECIMAL(10,2),
    requires_doctor            BOOLEAN        NOT NULL DEFAULT FALSE,
    is_active                  BOOLEAN        NOT NULL DEFAULT TRUE,
    slug                       VARCHAR(120),
    subtitle                   VARCHAR(255),
    landing_category           VARCHAR(60),
    icon_key                   VARCHAR(120),
    is_featured                BOOLEAN        NOT NULL DEFAULT FALSE,
    show_on_landing            BOOLEAN        NOT NULL DEFAULT FALSE,
    sort_order                 INTEGER        NOT NULL DEFAULT 0,
    organization_id            UUID    NOT NULL REFERENCES organizations(id),
    created_by                 UUID,
    updated_by                 UUID,
    deleted_at                 TIMESTAMP,
    created_at                 TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at                 TIMESTAMP      NOT NULL DEFAULT NOW()
);
```

**Komisi:** kolom tanpa `offering` adalah rate **handling**. Kolom `*_offering_*` bersifat nullable; saat offering commission berlaku untuk suatu transaction item, rate offering menggantikan handling agar komisi tidak terduplikasi.

---

## Tabel: `product_categories`

```sql
CREATE TABLE product_categories (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
    organization_id UUID  NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `products`

```sql
CREATE TABLE products (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255)   NOT NULL,
    category        VARCHAR(100),
    sku             VARCHAR(100),
    supplier        VARCHAR(255),
    purchase_price  DECIMAL(15,2)  NOT NULL DEFAULT 0,
    selling_price   DECIMAL(15,2)  NOT NULL DEFAULT 0,
    current_stock   INTEGER        NOT NULL DEFAULT 0,
    minimum_stock   INTEGER        NOT NULL DEFAULT 0,
    unit            VARCHAR(50),
    expiry_date     DATE,           -- nullable: models.NullableTime
    is_active       BOOLEAN        NOT NULL DEFAULT TRUE,
    is_consumable   BOOLEAN        NOT NULL DEFAULT FALSE,  -- produk habis pakai
    consumable_category VARCHAR(100),
    doctor_commission_type     VARCHAR(20),   -- handling, optional
    doctor_commission_value    DECIMAL(10,2),
    therapist_commission_type  VARCHAR(20),   -- handling, optional
    therapist_commission_value DECIMAL(10,2),
    doctor_offering_commission_type     VARCHAR(20), -- offering, optional
    doctor_offering_commission_value    DECIMAL(10,2),
    therapist_offering_commission_type  VARCHAR(20), -- offering, optional
    therapist_offering_commission_value DECIMAL(10,2),
    organization_id UUID    NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP      NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `staff`

```sql
CREATE TABLE staff (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID  REFERENCES users(id),  -- nullable: staff tanpa akun login
    full_name       VARCHAR(255) NOT NULL,
    role            VARCHAR(50)  NOT NULL,   -- "doctor" | "therapist" | "cashier"
    phone           VARCHAR(50),
    email           VARCHAR(255),
    specialization  VARCHAR(255),
    is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
    organization_id UUID  NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `appointments`

```sql
CREATE TABLE appointments (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    patient_id       UUID NOT NULL REFERENCES patients(id),
    service_id       UUID REFERENCES services(id),
    doctor_id        UUID REFERENCES staff(id),
    therapist_id     UUID REFERENCES staff(id),
    scheduled_at     TIMESTAMP   NOT NULL,
    duration_minutes INTEGER     NOT NULL DEFAULT 60,
    status           VARCHAR(50) NOT NULL DEFAULT 'scheduled',
    -- status: scheduled | confirmed | completed | cancelled | no_show
    source           VARCHAR(20) DEFAULT 'appointment',  -- "appointment" (kalender) | "walk_in" (queue) | "online_booking" (landing)
    booking_code     VARCHAR(32),
    promo_code       VARCHAR(40),
    quiz_submission_id UUID,
    notes            TEXT,
    reminder_sent_at TIMESTAMP,  -- tracking pengiriman reminder WA
    organization_id  UUID NOT NULL REFERENCES organizations(id),
    created_by       UUID,
    updated_by       UUID,
    deleted_at       TIMESTAMP,
    created_at       TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMP   NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `transactions`

```sql
CREATE TABLE transactions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_code VARCHAR(50)    UNIQUE NOT NULL,
    appointment_id   UUID    REFERENCES appointments(id),
    patient_id       UUID    NOT NULL REFERENCES patients(id),
    subtotal         DECIMAL(15,2)  NOT NULL DEFAULT 0,
    discount_amount  DECIMAL(15,2)  NOT NULL DEFAULT 0,
    discount_type    VARCHAR(20),   -- "percentage" | "fixed"
    total_amount     DECIMAL(15,2)  NOT NULL DEFAULT 0,
    tax_amount       DECIMAL(15,2)  NOT NULL DEFAULT 0,
    payment_method   VARCHAR(50),
    payment_status   VARCHAR(50)    NOT NULL DEFAULT 'pending',
    -- payment_status: pending | paid | cancelled | refunded
    notes            TEXT,
    paid_at          TIMESTAMP,
    organization_id  UUID    NOT NULL REFERENCES organizations(id),
    created_by       UUID,
    updated_by       UUID,
    deleted_at       TIMESTAMP,
    created_at       TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMP      NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `transaction_items`

```sql
CREATE TABLE transaction_items (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id      UUID    NOT NULL REFERENCES transactions(id),
    item_type           VARCHAR(20)    NOT NULL,  -- "service" | "product"
    service_id          UUID    REFERENCES services(id),
    product_id          UUID    REFERENCES products(id),
    quantity            INTEGER        NOT NULL DEFAULT 1,
    unit_price          DECIMAL(15,2)  NOT NULL DEFAULT 0,
    discount_amount     DECIMAL(15,2)  NOT NULL DEFAULT 0,
    total_price         DECIMAL(15,2)  NOT NULL DEFAULT 0,
    doctor_id           UUID    REFERENCES staff(id),
    therapist_id        UUID    REFERENCES staff(id),
    commission_eligible BOOLEAN        NOT NULL DEFAULT TRUE,
    commission_notes    TEXT,
    selected_consumable_product_id UUID REFERENCES products(id),
    organization_id     UUID    NOT NULL REFERENCES organizations(id),
    created_by          UUID,
    updated_by          UUID,
    deleted_at          TIMESTAMP,
    created_at          TIMESTAMP      NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `commissions`

```sql
CREATE TABLE commissions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    staff_id            UUID    NOT NULL REFERENCES staff(id),
    staff_role          VARCHAR(50)    NOT NULL,
    transaction_id      UUID    NOT NULL REFERENCES transactions(id),
    transaction_item_id UUID    NOT NULL REFERENCES transaction_items(id),
    base_amount         DECIMAL(15,2)  NOT NULL,
    commission_type     VARCHAR(20)    NOT NULL,   -- "percentage" | "fixed"
    commission_value    DECIMAL(15,2)  NOT NULL,
    commission_amount   DECIMAL(15,2)  NOT NULL,
    status              VARCHAR(50)    NOT NULL DEFAULT 'pending',
    commission_reason   VARCHAR(20),   -- "handling" | "offering"; NULL untuk data lama
    -- status: pending | paid | cancelled
    organization_id     UUID    NOT NULL REFERENCES organizations(id),
    created_by          UUID,
    updated_by          UUID,
    deleted_at          TIMESTAMP,
    created_at          TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP      NOT NULL DEFAULT NOW()
);
```

**Notes:** Komisi di-generate otomatis saat `payment_status = paid` di transaksi.

---

## Tabel: `visit_notes`

```sql
CREATE TABLE IF NOT EXISTS visit_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    patient_id UUID NOT NULL REFERENCES patients(id),
    appointment_id UUID REFERENCES appointments(id) ON DELETE SET NULL,
    visit_date DATE NOT NULL,
    diagnosis TEXT,
    patient_condition_before TEXT,
    treatment_performed TEXT,
    treatment_outcome TEXT,
    follow_up_notes TEXT,
    next_visit_recommended DATE,
    doctor_id UUID REFERENCES staff(id),
    organization_id UUID REFERENCES organizations(id),
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id),
    deleted_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

---

## Tabel: `clinic_settings`

```sql
CREATE TABLE clinic_settings (
    id                           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_name                  VARCHAR(255),
    address                      TEXT,
    phone                        VARCHAR(50),
    email                        VARCHAR(255),
    tax_rate                     DECIMAL(5,2)   NOT NULL DEFAULT 0,
    tax_inclusive                BOOLEAN        NOT NULL DEFAULT FALSE,
    low_stock_alerts             BOOLEAN        NOT NULL DEFAULT TRUE,
    appointment_reminders        BOOLEAN        NOT NULL DEFAULT TRUE,
    expiry_warnings              BOOLEAN        NOT NULL DEFAULT TRUE,
    reminder_hours_before        INTEGER        NOT NULL DEFAULT 24,
    whatsapp_reminder_enabled    BOOLEAN        NOT NULL DEFAULT FALSE,
    email_reminder_enabled       BOOLEAN        NOT NULL DEFAULT FALSE,
    whatsapp_business_phone_id   VARCHAR(100),
    logo_url                     TEXT,
    invoice_header_title         VARCHAR(255),
    invoice_header_description   TEXT,
    invoice_footer_text          TEXT,
    wa_invoice_header_title      VARCHAR(255),  -- WA-specific invoice header
    wa_invoice_header_description TEXT,
    wa_invoice_footer_text       TEXT,
    organization_id              UUID    NOT NULL REFERENCES organizations(id),
    created_by                   UUID,
    updated_by                   UUID,
    deleted_at                   TIMESTAMP,
    created_at                   TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at                   TIMESTAMP      NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `stock_movements`

```sql
CREATE TABLE stock_movements (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id      UUID NOT NULL REFERENCES products(id),
    movement_type   VARCHAR(20) NOT NULL,  -- "in" | "out" | "adjustment"
    quantity        INTEGER     NOT NULL,
    reason          VARCHAR(255),
    reference_id    UUID,           -- optional: link ke transaction
    reference_type  VARCHAR(50),           -- optional: "transaction"
    notes           TEXT,
    organization_id UUID NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    created_at      TIMESTAMP   NOT NULL DEFAULT NOW()
    -- TIDAK ada updated_by / deleted_at karena bersifat immutable
);
```

---

## Tabel: `service_consumables`

```sql
CREATE TABLE service_consumables (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id      UUID    NOT NULL REFERENCES services(id),
    product_id      UUID    NOT NULL REFERENCES products(id),
    quantity_used   DECIMAL(10,3)  NOT NULL DEFAULT 1,
    organization_id UUID    NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP      NOT NULL DEFAULT NOW(),
    UNIQUE(service_id, product_id)
);
```

> **Legacy:** `service_consumables` adalah mapping satu produk per service dari implementasi lama. Konfigurasi baru menggunakan tabel group di bawah.

---

## Tabel: `service_consumable_groups`

Satu row mewakili satu kebutuhan produk habis pakai per service, misalnya satu masker per sesi.

```sql
CREATE TABLE service_consumable_groups (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id      UUID    NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    name            VARCHAR(255)   NOT NULL,
    quantity_used   DECIMAL(10,3)  NOT NULL DEFAULT 1,
    organization_id UUID    REFERENCES organizations(id),
    created_by      UUID    REFERENCES users(id),
    updated_by      UUID    REFERENCES users(id),
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP      DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP      DEFAULT CURRENT_TIMESTAMP
);
```

## Tabel: `service_consumable_group_items`

Produk alternatif yang dapat memenuhi sebuah group. Nilai `priority` lebih kecil berarti diprioritaskan lebih tinggi.

```sql
CREATE TABLE service_consumable_group_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id        UUID NOT NULL REFERENCES service_consumable_groups(id) ON DELETE CASCADE,
    product_id      UUID NOT NULL REFERENCES products(id),
    priority        INT NOT NULL DEFAULT 0,
    organization_id UUID REFERENCES organizations(id),
    created_by      UUID REFERENCES users(id),
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (group_id, product_id)
);
```

`transaction_items.selected_consumable_product_id` menyimpan product alternatif yang dipilih kasir untuk satu item service. Saat pembayaran, stok product tersebut dikurangi dan dicatat sebagai stock movement dengan `reason = 'service_consumable'`.

> **Batasan saat ini:** satu `transaction_item` hanya dapat merekam satu selected product. Jika satu service memiliki lebih dari satu group, tidak ada tabel detail pilihan per group sehingga model ini belum mendukung semua group secara penuh.

---

## Tabel: `cms_pages`

```sql
CREATE TABLE cms_pages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    page_id         VARCHAR(100) NOT NULL,    -- slug/identifier halaman (e.g. "home", "about")
    data            JSONB,                     -- konten halaman (schema bebas)
    organization_id UUID REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP   NOT NULL DEFAULT NOW(),
    UNIQUE(page_id, organization_id)
);
```

`UNIQUE(page_id, organization_id)` membuat setiap tenant dapat menyimpan page yang sama, misalnya `promotions`, tanpa menimpa tenant lain. Row legacy dengan `organization_id = NULL` tetap dapat menjadi fallback saat tenant belum memiliki page CMS sendiri; row tenant selalu diprioritaskan saat dibaca.

---

## Tabel: `whatsapp_devices` & Related

Tabel untuk WhatsApp multi-device (whatsmeow):

```sql
-- Device sessions
CREATE TABLE whatsapp_devices (
    jid             VARCHAR(100) PRIMARY KEY,  -- WhatsApp JID
    org_id          UUID  NOT NULL,
    label           VARCHAR(255),
    is_connected    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- Message storage (untuk history)
CREATE TABLE whatsapp_messages (
    id          BIGSERIAL    PRIMARY KEY,
    jid         VARCHAR(100) NOT NULL,
    message_id  VARCHAR(100) NOT NULL,
    sender      VARCHAR(100),
    content     TEXT,
    timestamp   TIMESTAMP,
    UNIQUE(jid, message_id)
);
```

---

## Tabel: Omnichannel

```sql
CREATE TABLE omni_conversations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID  NOT NULL,
    patient_id      UUID,
    channel         VARCHAR(50)  NOT NULL,   -- "whatsapp" | "email" | etc.
    external_id     VARCHAR(255),            -- ID dari channel eksternal
    status          VARCHAR(50)  NOT NULL DEFAULT 'open',
    assigned_to     UUID,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE omni_messages (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id  UUID NOT NULL REFERENCES omni_conversations(id),
    direction        VARCHAR(20) NOT NULL,   -- "inbound" | "outbound"
    content          TEXT,
    sender_id        UUID,
    is_read          BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMP   NOT NULL DEFAULT NOW()
);
```

---

## Tabel: `promotions` & Skin Quiz (`quiz_*`)

```sql
CREATE TABLE promotions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title            VARCHAR(160) NOT NULL,
    subtitle         VARCHAR(255),
    description      TEXT,
    banner_image_url TEXT,
    terms_conditions TEXT,
    promo_code       VARCHAR(40) NOT NULL,
    discount_type    VARCHAR(20) NOT NULL DEFAULT 'percentage',
    discount_value   DECIMAL(15,2) NOT NULL DEFAULT 0,
    starts_at        TIMESTAMP NOT NULL,
    ends_at          TIMESTAMP NOT NULL,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id  UUID NOT NULL REFERENCES organizations(id),
    created_by       UUID,
    updated_by       UUID,
    deleted_at       TIMESTAMP,
    created_at       TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE quiz_scenarios (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(120) NOT NULL,
    description     TEXT,
    is_active       BOOLEAN NOT NULL DEFAULT FALSE,
    organization_id UUID NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE quiz_questions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scenario_id     UUID REFERENCES quiz_scenarios(id) ON DELETE CASCADE,
    step_order      INTEGER NOT NULL,
    question_text   VARCHAR(255) NOT NULL,
    subtitle        VARCHAR(255),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id UUID NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE quiz_options (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES quiz_questions(id) ON DELETE CASCADE,
    label       VARCHAR(120) NOT NULL,
    description VARCHAR(255),
    icon_name   VARCHAR(50),
    tag_key     VARCHAR(60) NOT NULL,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE quiz_recommendation_rules (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scenario_id            UUID REFERENCES quiz_scenarios(id) ON DELETE CASCADE,
    name                   VARCHAR(120) NOT NULL,
    priority               INTEGER NOT NULL DEFAULT 100,
    required_tags          JSONB NOT NULL DEFAULT '[]'::jsonb,
    recommended_service_id UUID NOT NULL REFERENCES services(id),
    custom_headline        VARCHAR(200) NOT NULL,
    custom_reason          TEXT NOT NULL,
    promo_code             VARCHAR(40),
    is_fallback            BOOLEAN NOT NULL DEFAULT FALSE,
    is_active              BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id        UUID NOT NULL REFERENCES organizations(id),
    created_by             UUID,
    updated_by             UUID,
    deleted_at             TIMESTAMP,
    created_at             TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE quiz_submissions (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scenario_id            UUID REFERENCES quiz_scenarios(id) ON DELETE SET NULL,
    session_token          VARCHAR(120),
    selected_tags          JSONB NOT NULL DEFAULT '[]'::jsonb,
    matched_rule_id        UUID REFERENCES quiz_recommendation_rules(id) ON DELETE SET NULL,
    recommended_service_id UUID REFERENCES services(id) ON DELETE SET NULL,
    organization_id        UUID NOT NULL REFERENCES organizations(id),
    created_at             TIMESTAMP NOT NULL DEFAULT NOW()
);
```

---

## Index Penting

```sql
-- Multi-tenant indexes (semua tabel bisnis)
CREATE INDEX IF NOT EXISTS idx_<table>_org ON <table>(organization_id);

-- Soft delete index
CREATE INDEX IF NOT EXISTS idx_<table>_deleted ON <table>(deleted_at);

-- Lookup indexes
CREATE INDEX IF NOT EXISTS idx_patients_code      ON patients(patient_code);
CREATE INDEX IF NOT EXISTS idx_patients_phone     ON patients(phone);
CREATE INDEX IF NOT EXISTS idx_transactions_code  ON transactions(transaction_code);
CREATE INDEX IF NOT EXISTS idx_stock_product      ON stock_movements(product_id);
CREATE INDEX IF NOT EXISTS idx_service_consumable ON service_consumables(service_id, product_id);
CREATE INDEX IF NOT EXISTS idx_scg_service        ON service_consumable_groups(service_id);
CREATE INDEX IF NOT EXISTS idx_scg_org            ON service_consumable_groups(organization_id);
CREATE INDEX IF NOT EXISTS idx_scg_active         ON service_consumable_groups(service_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_scgi_group         ON service_consumable_group_items(group_id);
CREATE INDEX IF NOT EXISTS idx_scgi_product       ON service_consumable_group_items(product_id);
CREATE INDEX IF NOT EXISTS idx_scgi_active        ON service_consumable_group_items(group_id) WHERE deleted_at IS NULL;

-- Transactions: appointment lookup (partial, non-deleted only)
CREATE INDEX IF NOT EXISTS idx_transactions_appointment ON transactions(appointment_id) WHERE appointment_id IS NOT NULL AND deleted_at IS NULL;

-- Visit notes indexes
CREATE INDEX IF NOT EXISTS idx_visit_notes_patient ON visit_notes(patient_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_visit_notes_org     ON visit_notes(organization_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_visit_notes_date    ON visit_notes(visit_date DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_visit_notes_doctor  ON visit_notes(doctor_id) WHERE deleted_at IS NULL AND doctor_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_visit_notes_appt    ON visit_notes(appointment_id) WHERE appointment_id IS NOT NULL;

-- Landing, promotions, online booking & Skin Quiz indexes
CREATE UNIQUE INDEX IF NOT EXISTS idx_services_org_slug_unique        ON services(organization_id, slug) WHERE slug IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_appointments_booking_code_unique ON appointments(booking_code) WHERE booking_code IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_promotions_org_code_unique      ON promotions(organization_id, UPPER(promo_code)) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_promotions_window                      ON promotions(organization_id, is_active, starts_at, ends_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_quiz_scenarios_org_active              ON quiz_scenarios(organization_id, is_active) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_quiz_questions_org_order               ON quiz_questions(organization_id, is_active, step_order) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_quiz_questions_scenario                ON quiz_questions(scenario_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_quiz_options_question_sort             ON quiz_options(question_id, sort_order);
CREATE INDEX IF NOT EXISTS idx_quiz_rules_org_active                  ON quiz_recommendation_rules(organization_id, is_active, priority) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_quiz_rules_scenario                    ON quiz_recommendation_rules(scenario_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_quiz_submissions_org_created           ON quiz_submissions(organization_id, created_at DESC);

-- Composite & hot-path multi-tenant indexes
CREATE INDEX IF NOT EXISTS idx_org_members_org_user_active            ON organization_members(org_id, user_id) WHERE deleted_at IS NULL AND is_active = true;
CREATE INDEX IF NOT EXISTS idx_user_permissions_user_org              ON user_permissions(user_id, org_id);
CREATE INDEX IF NOT EXISTS idx_appointments_org_scheduled             ON appointments(organization_id, scheduled_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_appointments_patient_scheduled         ON appointments(patient_id, scheduled_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_appointments_reminder_pending          ON appointments(scheduled_at) WHERE status = 'scheduled' AND reminder_sent_at IS NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_appointments_org_quiz                  ON appointments(organization_id) WHERE quiz_submission_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_org_created               ON transactions(organization_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_org_paid_created          ON transactions(organization_id, created_at DESC) WHERE payment_status = 'paid' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_patient_created           ON transactions(patient_id, created_at DESC) WHERE deleted_at IS NULL AND patient_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_transaction_items_tx_active            ON transaction_items(transaction_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_patients_org_name                      ON patients(organization_id, full_name) WHERE deleted_at IS NULL AND is_active = true;
CREATE INDEX IF NOT EXISTS idx_services_org_landing                   ON services(organization_id, COALESCE(sort_order, 0), name) WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true AND COALESCE(show_on_landing, false) = true;
CREATE INDEX IF NOT EXISTS idx_services_org_name                      ON services(organization_id, name) WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;
CREATE INDEX IF NOT EXISTS idx_products_org_name                      ON products(organization_id, name) WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;
CREATE INDEX IF NOT EXISTS idx_commissions_org_created                ON commissions(organization_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stock_movements_org_created            ON stock_movements(organization_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_consumable_usage_org_created           ON consumable_usage_logs(organization_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_omni_conversations_org_last_msg        ON omni_conversations(organization_id, last_message_at DESC);
CREATE INDEX IF NOT EXISTS idx_omni_conversations_lookup              ON omni_conversations(organization_id, platform, customer_identifier);
CREATE INDEX IF NOT EXISTS idx_omni_messages_conv_ts                  ON omni_messages(conversation_id, timestamp DESC);
```

---

## Migrations Notes

- Semua DDL di `internal/database/migrations.go` sebagai SQL string constants
- **Idempotent**: `CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT EXISTS`, `ON CONFLICT DO NOTHING`
- Migrasi dijalankan **otomatis** saat startup (`database.RunMigrations()`)
- Untuk schema baru, **buat database fresh** agar schema koheren
- Urutan migrasi: createSchema → createIndexes → seed permissions → seed role_permissions → alterations

---

_Last updated: 2026-12-05_
