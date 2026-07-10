-- ============================================================================
-- Thai Personal Income Tax & Expense Tracker - Database Schema
-- PostgreSQL 14+
-- ============================================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ----------------------------------------------------------------------------
-- Users
-- ----------------------------------------------------------------------------
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    full_name       VARCHAR(255) NOT NULL,
    tax_id          VARCHAR(13),                    -- เลขประจำตัวผู้เสียภาษี
    marital_status  VARCHAR(20) DEFAULT 'single' CHECK (marital_status IN ('single','married_joint','married_separate')),
    has_disability  BOOLEAN DEFAULT FALSE,
    dark_mode       BOOLEAN DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ----------------------------------------------------------------------------
-- Wallets (ระบบหลายกระเป๋า)
-- ----------------------------------------------------------------------------
CREATE TABLE wallets (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,           -- เช่น "บัญชีเงินเดือน", "เงินสด"
    wallet_type     VARCHAR(30) NOT NULL DEFAULT 'bank' CHECK (wallet_type IN ('bank','cash','ewallet','credit_card','other')),
    color           VARCHAR(7) DEFAULT '#4F46E5',
    icon            VARCHAR(50) DEFAULT 'wallet',
    opening_balance NUMERIC(14,2) NOT NULL DEFAULT 0,
    is_archived     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ----------------------------------------------------------------------------
-- Income Categories mapped to Thai tax law sections มาตรา 40(1)-40(8)
-- ----------------------------------------------------------------------------
CREATE TABLE income_categories (
    id                  SERIAL PRIMARY KEY,
    code                VARCHAR(10) NOT NULL UNIQUE,      -- '40_1' .. '40_8'
    name_th             VARCHAR(150) NOT NULL,
    name_en             VARCHAR(150) NOT NULL,
    description         TEXT,
    deduction_type      VARCHAR(20) NOT NULL CHECK (deduction_type IN ('flat','actual','choice_40_or_actual','none')),
    deduction_flat_rate NUMERIC(5,2),                     -- % เหมาจ่าย
    deduction_flat_cap  NUMERIC(14,2)                      -- เพดานเงินบาท (ถ้ามี)
);

INSERT INTO income_categories (code, name_th, name_en, description, deduction_type, deduction_flat_rate, deduction_flat_cap) VALUES
('40_1', 'เงินเดือน ค่าจ้าง โบนัส', 'Employment income', 'มาตรา 40(1)', 'flat', 50, 100000),
('40_2', 'ค่านายหน้า ค่าธรรมเนียม', 'Fees/commissions from services', 'มาตรา 40(2)', 'flat', 50, 100000),
('40_3', 'ค่าลิขสิทธิ์ / กู๊ดวิลล์', 'Royalties/goodwill', 'มาตรา 40(3)', 'flat', 50, 100000),
('40_4', 'ดอกเบี้ย เงินปันผล', 'Interest/dividends', 'มาตรา 40(4)', 'none', NULL, NULL),
('40_5', 'ค่าเช่าทรัพย์สิน', 'Rental income', 'มาตรา 40(5)', 'choice_40_or_actual', 30, NULL),
('40_6', 'วิชาชีพอิสระ (แพทย์ ทนาย วิศวกร ฯลฯ)', 'Independent professions', 'มาตรา 40(6)', 'choice_40_or_actual', 60, NULL),
('40_7', 'รับเหมาก่อสร้าง', 'Contractor income', 'มาตรา 40(7)', 'choice_40_or_actual', 60, NULL),
('40_8', 'ธุรกิจ พาณิชย์ ฟรีแลนซ์ทั่วไป', 'Business/freelance/other', 'มาตรา 40(8)', 'choice_40_or_actual', 60, NULL);

-- ----------------------------------------------------------------------------
-- Expense categories (สำหรับรายจ่ายทั่วไป ไม่เกี่ยวกับภาษีโดยตรง)
-- ----------------------------------------------------------------------------
CREATE TABLE expense_categories (
    id          SERIAL PRIMARY KEY,
    name_th     VARCHAR(150) NOT NULL,
    name_en     VARCHAR(150) NOT NULL,
    icon        VARCHAR(50) DEFAULT 'receipt',
    is_default  BOOLEAN NOT NULL DEFAULT TRUE
);

INSERT INTO expense_categories (name_th, name_en, icon) VALUES
('อาหาร', 'Food', 'utensils'),
('เดินทาง', 'Transport', 'car'),
('ที่อยู่อาศัย', 'Housing', 'home'),
('สาธารณูปโภค', 'Utilities', 'zap'),
('ช้อปปิ้ง', 'Shopping', 'shopping-bag'),
('สุขภาพ', 'Health', 'heart-pulse'),
('บันเทิง', 'Entertainment', 'film'),
('การศึกษา', 'Education', 'book'),
('ภาษี/ประกัน', 'Tax/Insurance', 'shield'),
('อื่นๆ', 'Other', 'more-horizontal');

-- ----------------------------------------------------------------------------
-- Deduction types (ค่าลดหย่อน) — master list with legal caps
-- ----------------------------------------------------------------------------
CREATE TABLE deduction_types (
    id              SERIAL PRIMARY KEY,
    code            VARCHAR(30) NOT NULL UNIQUE,   -- e.g. 'personal','spouse','ssf','rmf','life_insurance'
    name_th         VARCHAR(200) NOT NULL,
    name_en         VARCHAR(200) NOT NULL,
    category        VARCHAR(30) NOT NULL CHECK (category IN ('personal','insurance','investment','donation','interest','other')),
    max_amount      NUMERIC(14,2),                  -- เพดานตายตัว (บาท) ถ้ามี
    max_percent_income NUMERIC(5,2),                 -- เพดานเป็น % ของเงินได้ ถ้ามี
    combined_group  VARCHAR(30),                     -- กลุ่มที่รวมเพดานร่วมกัน เช่น 'ssf_rmf_pvd_group' รวมกันไม่เกิน 500,000
    is_active       BOOLEAN NOT NULL DEFAULT TRUE
);

INSERT INTO deduction_types (code, name_th, name_en, category, max_amount, max_percent_income, combined_group) VALUES
('personal',            'ลดหย่อนส่วนตัว',                'Personal allowance',            'personal',   60000,   NULL, NULL),
('spouse',              'คู่สมรส (ไม่มีเงินได้)',          'Spouse allowance',              'personal',   60000,   NULL, NULL),
('child',               'บุตร (คนละ)',                    'Child allowance',               'personal',   30000,   NULL, NULL),
('child_second_plus',   'บุตรคนที่ 2 เป็นต้นไป (เกิดปี 61+)', 'Second+ child (born 2018+)',   'personal',   60000,   NULL, NULL),
('parent',              'เลี้ยงดูบิดามารดา (คนละ)',       'Parent care allowance',         'personal',   30000,   NULL, NULL),
('disabled_care',       'อุปการะผู้พิการ/ทุพพลภาพ',        'Disabled dependent care',       'personal',   60000,   NULL, NULL),
('life_insurance',      'ประกันชีวิต',                     'Life insurance',                'insurance',  100000,  NULL, NULL),
('health_insurance',    'ประกันสุขภาพตนเอง',              'Health insurance (self)',       'insurance',  25000,   NULL, 'health_life_combined_100k'),
('parent_health_ins',   'ประกันสุขภาพบิดามารดา',           'Parent health insurance',       'insurance',  15000,   NULL, NULL),
('social_security',     'ประกันสังคม',                     'Social security fund',          'insurance',  9000,    NULL, NULL),
('ssf',                 'กองทุน SSF',                      'Super Savings Fund',            'investment', 200000,  30,   'ssf_rmf_pvd_group'),
('rmf',                 'กองทุน RMF',                      'Retirement Mutual Fund',        'investment', 500000,  30,   'ssf_rmf_pvd_group'),
('pvd',                 'กองทุนสำรองเลี้ยงชีพ (PVD)',      'Provident Fund',                'investment', 500000,  15,   'ssf_rmf_pvd_group'),
('nsf',                 'กองทุนการออมแห่งชาติ (กอช.)',     'National Savings Fund',         'investment', 30000,   NULL, NULL),
('pension_insurance',   'ประกันชีวิตแบบบำนาญ',             'Pension insurance',             'insurance',  200000,  15,   NULL),
('home_loan_interest',  'ดอกเบี้ยเงินกู้ยืมเพื่อที่อยู่อาศัย', 'Home loan interest',          'interest',   100000,  NULL, NULL),
('donation_general',    'เงินบริจาคทั่วไป',                 'General donation',              'donation',   NULL,    10,   NULL),
('donation_education',  'เงินบริจาคเพื่อการศึกษา/กีฬา (2 เท่า)', 'Education/sports donation (2x)', 'donation', NULL,  10,   NULL),
('easy_ereceipt',       'ช้อปดีมีคืน / Easy E-Receipt',    'Shop tax refund scheme',        'other',      50000,   NULL, NULL);

-- ----------------------------------------------------------------------------
-- Tax brackets (ภาษีเงินได้บุคคลธรรมดา แบบขั้นบันได)
-- ----------------------------------------------------------------------------
CREATE TABLE tax_brackets (
    id          SERIAL PRIMARY KEY,
    tax_year    INT NOT NULL,
    min_income  NUMERIC(14,2) NOT NULL,
    max_income  NUMERIC(14,2),              -- NULL = ไม่มีเพดาน (ขั้นสูงสุด)
    rate        NUMERIC(5,2) NOT NULL       -- %
);

INSERT INTO tax_brackets (tax_year, min_income, max_income, rate) VALUES
(2026, 0,        150000,   0),
(2026, 150000,   300000,   5),
(2026, 300000,   500000,   10),
(2026, 500000,   750000,   15),
(2026, 750000,   1000000,  20),
(2026, 1000000,  2000000,  25),
(2026, 2000000,  5000000,  30),
(2026, 5000000,  NULL,     35);

-- ----------------------------------------------------------------------------
-- Transactions (บันทึกรายรับ-รายจ่าย)
-- ----------------------------------------------------------------------------
CREATE TABLE transactions (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    wallet_id           UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    transaction_type    VARCHAR(10) NOT NULL CHECK (transaction_type IN ('income','expense','transfer')),
    amount              NUMERIC(14,2) NOT NULL CHECK (amount >= 0),
    tx_date             DATE NOT NULL,
    note                TEXT,
    income_category_id  INT REFERENCES income_categories(id),   -- ใช้เมื่อ transaction_type = 'income'
    expense_category_id INT REFERENCES expense_categories(id),  -- ใช้เมื่อ transaction_type = 'expense'
    tax_year            INT NOT NULL,                            -- denormalized สำหรับ query เร็ว / multi-year history
    is_recurring        BOOLEAN NOT NULL DEFAULT FALSE,
    recurring_rule_id   UUID,                                    -- FK -> recurring_rules.id (nullable)
    receipt_id          UUID,                                    -- FK -> receipts.id (nullable, ผูกภายหลัง)
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_user_year ON transactions(user_id, tax_year);
CREATE INDEX idx_transactions_wallet ON transactions(wallet_id);
CREATE INDEX idx_transactions_date ON transactions(tx_date);
CREATE INDEX idx_transactions_type ON transactions(user_id, transaction_type, tax_year);

-- ----------------------------------------------------------------------------
-- Recurring rules (รายการประจำ เช่น เงินเดือน ค่าเช่า)
-- ----------------------------------------------------------------------------
CREATE TABLE recurring_rules (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    wallet_id           UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    transaction_type    VARCHAR(10) NOT NULL CHECK (transaction_type IN ('income','expense')),
    amount              NUMERIC(14,2) NOT NULL,
    income_category_id  INT REFERENCES income_categories(id),
    expense_category_id INT REFERENCES expense_categories(id),
    note                TEXT,
    frequency           VARCHAR(20) NOT NULL CHECK (frequency IN ('daily','weekly','monthly','yearly')),
    day_of_month        INT,                     -- 1-31 สำหรับ monthly
    start_date          DATE NOT NULL,
    end_date            DATE,
    next_run_date       DATE NOT NULL,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE transactions
    ADD CONSTRAINT fk_recurring_rule FOREIGN KEY (recurring_rule_id) REFERENCES recurring_rules(id) ON DELETE SET NULL;

-- ----------------------------------------------------------------------------
-- Receipts (ระบบคลังหลักฐาน + OCR)
-- ----------------------------------------------------------------------------
CREATE TABLE receipts (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    transaction_id      UUID REFERENCES transactions(id) ON DELETE SET NULL,
    file_path           VARCHAR(500) NOT NULL,       -- path/URL ใน object storage
    file_name           VARCHAR(255) NOT NULL,
    mime_type           VARCHAR(100),
    ocr_status          VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (ocr_status IN ('pending','processing','done','failed')),
    ocr_raw_text        TEXT,
    ocr_amount          NUMERIC(14,2),
    ocr_date            DATE,
    ocr_merchant_name   VARCHAR(255),
    ocr_confidence      NUMERIC(5,2),
    uploaded_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE transactions
    ADD CONSTRAINT fk_receipt FOREIGN KEY (receipt_id) REFERENCES receipts(id) ON DELETE SET NULL;

CREATE INDEX idx_receipts_user ON receipts(user_id);
CREATE INDEX idx_receipts_transaction ON receipts(transaction_id);

-- ----------------------------------------------------------------------------
-- Deduction entries (ค่าลดหย่อนที่ผู้ใช้กรอกจริงต่อปีภาษี)
-- ----------------------------------------------------------------------------
CREATE TABLE deduction_entries (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    deduction_type_id   INT NOT NULL REFERENCES deduction_types(id),
    tax_year            INT NOT NULL,
    amount              NUMERIC(14,2) NOT NULL CHECK (amount >= 0),
    quantity             INT DEFAULT 1,             -- เช่น จำนวนบุตร/บิดามารดา
    note                TEXT,
    receipt_id          UUID REFERENCES receipts(id),
    is_simulated        BOOLEAN NOT NULL DEFAULT FALSE,  -- TRUE = ใช้ใน What-If เท่านั้น ไม่นับจริง
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_deduction_entries_user_year ON deduction_entries(user_id, tax_year);

-- ----------------------------------------------------------------------------
-- Tax filing snapshots (สรุปยื่นแบบ ภ.ง.ด.90/91 ต่อปีภาษี — cache ผลคำนวณ)
-- ----------------------------------------------------------------------------
CREATE TABLE tax_filing_snapshots (
    id                      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id                 UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tax_year                INT NOT NULL,
    form_type               VARCHAR(10) NOT NULL CHECK (form_type IN ('90','91')),
    total_income            NUMERIC(14,2) NOT NULL,
    total_expense_deduction NUMERIC(14,2) NOT NULL,
    total_allowance         NUMERIC(14,2) NOT NULL,
    net_income              NUMERIC(14,2) NOT NULL,
    tax_due                 NUMERIC(14,2) NOT NULL,
    tax_withheld            NUMERIC(14,2) NOT NULL DEFAULT 0,
    tax_payable_or_refund   NUMERIC(14,2) NOT NULL,
    breakdown_json          JSONB NOT NULL,
    generated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(user_id, tax_year, form_type)
);

-- ----------------------------------------------------------------------------
-- Notifications / Alerts (ฐานภาษี, เพดานลดหย่อน)
-- ----------------------------------------------------------------------------
CREATE TABLE alerts (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    alert_type  VARCHAR(30) NOT NULL CHECK (alert_type IN ('bracket_jump','deduction_limit','goal_progress','system')),
    severity    VARCHAR(10) NOT NULL DEFAULT 'info' CHECK (severity IN ('info','warning','critical')),
    title       VARCHAR(255) NOT NULL,
    message     TEXT NOT NULL,
    is_read     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_alerts_user_unread ON alerts(user_id, is_read);

-- ----------------------------------------------------------------------------
-- Deduction goals (เป้าหมายลดหย่อนต่อปี สำหรับ dashboard progress)
-- ----------------------------------------------------------------------------
CREATE TABLE deduction_goals (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    deduction_type_id   INT NOT NULL REFERENCES deduction_types(id),
    tax_year            INT NOT NULL,
    target_amount       NUMERIC(14,2) NOT NULL,
    UNIQUE(user_id, deduction_type_id, tax_year)
);

-- ----------------------------------------------------------------------------
-- Trigger: auto-update updated_at
-- ----------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_transactions_updated_at BEFORE UPDATE ON transactions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_deduction_entries_updated_at BEFORE UPDATE ON deduction_entries
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
