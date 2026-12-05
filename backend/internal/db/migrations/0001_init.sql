-- LegalEase AI – initial schema (SQLite dialect, written to stay portable to PostgreSQL).
-- IDs are UUID strings (TEXT). Times are UTC, stored by GORM as DATETIME (TIMESTAMP in Postgres).
-- Bilingual text uses *_en / *_hi column pairs.

-- ───────────── Identity & access ─────────────
CREATE TABLE users (
    id              TEXT PRIMARY KEY,
    email           TEXT NOT NULL UNIQUE,
    phone           TEXT,
    full_name       TEXT NOT NULL,
    password_hash   TEXT NOT NULL,
    role            TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('user','admin','notary','vendor')),
    preferred_lang  TEXT NOT NULL DEFAULT 'en' CHECK (preferred_lang IN ('en','hi')),
    state_code      TEXT NOT NULL DEFAULT 'RJ',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    failed_logins   INTEGER NOT NULL DEFAULT 0,
    locked_until    DATETIME,
    created_at      DATETIME NOT NULL,
    updated_at      DATETIME NOT NULL
);

CREATE TABLE refresh_tokens (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  TEXT NOT NULL UNIQUE,          -- SHA-256 of the opaque token; the token itself is never stored
    expires_at  DATETIME NOT NULL,
    revoked_at  DATETIME,
    ip          TEXT,
    user_agent  TEXT,
    created_at  DATETIME NOT NULL
);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);

-- ───────────── Geography ─────────────
CREATE TABLE states (
    code       TEXT PRIMARY KEY,               -- 'RJ'
    name_en    TEXT NOT NULL,
    name_hi    TEXT NOT NULL,
    is_active  BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE districts (
    id          TEXT PRIMARY KEY,
    state_code  TEXT NOT NULL REFERENCES states(code),
    name_en     TEXT NOT NULL,
    name_hi     TEXT NOT NULL,
    UNIQUE (state_code, name_en)
);

-- ───────────── Government certificates ─────────────
CREATE TABLE certificates (
    id                    TEXT PRIMARY KEY,
    state_code            TEXT NOT NULL REFERENCES states(code),
    slug                  TEXT NOT NULL,
    name_en               TEXT NOT NULL,
    name_hi               TEXT NOT NULL,
    description_en        TEXT NOT NULL DEFAULT '',
    description_hi        TEXT NOT NULL DEFAULT '',
    issuing_authority_en  TEXT NOT NULL DEFAULT '',
    issuing_authority_hi  TEXT NOT NULL DEFAULT '',
    fee_en                TEXT NOT NULL DEFAULT '',
    fee_hi                TEXT NOT NULL DEFAULT '',
    processing_time_en    TEXT NOT NULL DEFAULT '',
    processing_time_hi    TEXT NOT NULL DEFAULT '',
    official_url          TEXT NOT NULL,      -- must be on the government domain allowlist
    source_url            TEXT NOT NULL,      -- page the information was taken from
    verification_status   TEXT NOT NULL DEFAULT 'unverified' CHECK (verification_status IN ('unverified','verified','stale')),
    last_verified_on      DATE,
    verified_by           TEXT REFERENCES users(id),
    created_at            DATETIME NOT NULL,
    updated_at            DATETIME NOT NULL,
    UNIQUE (state_code, slug)
);

CREATE TABLE certificate_documents (
    id              TEXT PRIMARY KEY,
    certificate_id  TEXT NOT NULL REFERENCES certificates(id) ON DELETE CASCADE,
    name_en         TEXT NOT NULL,
    name_hi         TEXT NOT NULL,
    mandatory       BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE certificate_steps (
    id              TEXT PRIMARY KEY,
    certificate_id  TEXT NOT NULL REFERENCES certificates(id) ON DELETE CASCADE,
    step_no         INTEGER NOT NULL,
    text_en         TEXT NOT NULL,
    text_hi         TEXT NOT NULL,
    UNIQUE (certificate_id, step_no)
);

-- ───────────── Government schemes ─────────────
CREATE TABLE schemes (
    id                   TEXT PRIMARY KEY,
    state_code           TEXT REFERENCES states(code),   -- NULL = central scheme
    slug                 TEXT NOT NULL UNIQUE,
    name_en              TEXT NOT NULL,
    name_hi              TEXT NOT NULL,
    department_en        TEXT NOT NULL DEFAULT '',
    department_hi        TEXT NOT NULL DEFAULT '',
    category             TEXT NOT NULL,                   -- scholarship | health | pension | women | farmer | housing | employment | other
    benefit_en           TEXT NOT NULL DEFAULT '',
    benefit_hi           TEXT NOT NULL DEFAULT '',
    description_en       TEXT NOT NULL DEFAULT '',
    description_hi       TEXT NOT NULL DEFAULT '',
    procedure_en         TEXT NOT NULL DEFAULT '',
    procedure_hi         TEXT NOT NULL DEFAULT '',
    eligibility_rules    TEXT NOT NULL DEFAULT '{}',      -- JSON, see internal/modules/schemes/eligibility.go
    official_url         TEXT NOT NULL,
    apply_url            TEXT NOT NULL DEFAULT '',
    source_url           TEXT NOT NULL,
    deadline             DATE,
    verification_status  TEXT NOT NULL DEFAULT 'unverified' CHECK (verification_status IN ('unverified','verified','stale')),
    last_verified_on     DATE,
    verified_by          TEXT REFERENCES users(id),
    is_active            BOOLEAN NOT NULL DEFAULT TRUE,
    created_at           DATETIME NOT NULL,
    updated_at           DATETIME NOT NULL
);
CREATE INDEX idx_schemes_state_category ON schemes(state_code, category);

CREATE TABLE scheme_documents (
    id         TEXT PRIMARY KEY,
    scheme_id  TEXT NOT NULL REFERENCES schemes(id) ON DELETE CASCADE,
    name_en    TEXT NOT NULL,
    name_hi    TEXT NOT NULL,
    mandatory  BOOLEAN NOT NULL DEFAULT TRUE
);

-- ───────────── Legal drafts ─────────────
CREATE TABLE legal_templates (
    id          TEXT PRIMARY KEY,
    slug        TEXT NOT NULL UNIQUE,
    kind        TEXT NOT NULL CHECK (kind IN ('affidavit','agreement','declaration','undertaking')),
    title_en    TEXT NOT NULL,
    title_hi    TEXT NOT NULL,
    body_en     TEXT NOT NULL,                 -- Go text/template using {{.field}}
    body_hi     TEXT NOT NULL,
    fields      TEXT NOT NULL,                 -- JSON array of {name,label_en,label_hi,required,max_len}
    version     INTEGER NOT NULL DEFAULT 1,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  DATETIME NOT NULL,
    updated_at  DATETIME NOT NULL
);

CREATE TABLE drafts (
    id                TEXT PRIMARY KEY,
    user_id           TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    template_id       TEXT NOT NULL REFERENCES legal_templates(id),
    template_version  INTEGER NOT NULL,
    lang              TEXT NOT NULL CHECK (lang IN ('en','hi')),
    inputs            TEXT NOT NULL,           -- JSON
    output            TEXT NOT NULL,
    created_at        DATETIME NOT NULL
);
CREATE INDEX idx_drafts_user ON drafts(user_id);

-- ───────────── Notary & stamp vendor directory ─────────────
CREATE TABLE directory_listings (
    id                   TEXT PRIMARY KEY,
    owner_user_id        TEXT UNIQUE REFERENCES users(id) ON DELETE SET NULL,
    kind                 TEXT NOT NULL CHECK (kind IN ('notary','stamp_vendor')),
    name                 TEXT NOT NULL,
    state_code           TEXT NOT NULL REFERENCES states(code),
    district_id          TEXT REFERENCES districts(id),
    address              TEXT NOT NULL DEFAULT '',
    phone                TEXT NOT NULL DEFAULT '',
    email                TEXT NOT NULL DEFAULT '',
    languages            TEXT NOT NULL DEFAULT 'hi,en',
    licence_no           TEXT NOT NULL DEFAULT '',
    licence_authority    TEXT NOT NULL DEFAULT '',
    verification_status  TEXT NOT NULL DEFAULT 'pending' CHECK (verification_status IN ('pending','verified','rejected')),
    verified_on          DATE,
    verified_by          TEXT REFERENCES users(id),
    created_at           DATETIME NOT NULL,
    updated_at           DATETIME NOT NULL
);
CREATE INDEX idx_directory_kind_district ON directory_listings(kind, district_id);

-- ───────────── Application tracking & reminders ─────────────
CREATE TABLE applications (
    id             TEXT PRIMARY KEY,
    user_id        TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title          TEXT NOT NULL,
    department     TEXT NOT NULL DEFAULT '',
    portal_url     TEXT NOT NULL DEFAULT '',
    reference_no   TEXT NOT NULL DEFAULT '',
    status         TEXT NOT NULL DEFAULT 'submitted' CHECK (status IN ('draft','submitted','in_review','approved','rejected','closed')),
    submitted_on   DATE,
    expected_by    DATE,
    notes          TEXT NOT NULL DEFAULT '',
    created_at     DATETIME NOT NULL,
    updated_at     DATETIME NOT NULL
);
CREATE INDEX idx_applications_user ON applications(user_id);


-- ───────────── Documents (encrypted local storage) ─────────────
CREATE TABLE documents (
    id                TEXT PRIMARY KEY,
    user_id           TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    original_name     TEXT NOT NULL,
    storage_key       TEXT NOT NULL UNIQUE,    -- random name inside STORAGE_DIR/objects
    mime_type         TEXT NOT NULL,
    size_bytes        INTEGER NOT NULL,
    sha256            TEXT NOT NULL,           -- hash of the original plaintext bytes
    phash             TEXT,                    -- 64-bit perceptual hash (hex), images only
    simhash           TEXT,                    -- 64-bit SimHash of OCR text (hex)
    category          TEXT NOT NULL DEFAULT 'other',
    scan_status       TEXT NOT NULL DEFAULT 'pending' CHECK (scan_status IN ('pending','clean','infected','unavailable','error')),
    scan_detail       TEXT NOT NULL DEFAULT '',
    ocr_status        TEXT NOT NULL DEFAULT 'pending' CHECK (ocr_status IN ('pending','done','unavailable','unsupported','error')),
    ocr_text_enc      BLOB,                    -- OCR text, AES-256-GCM encrypted
    metadata          TEXT NOT NULL DEFAULT '{}',
    expires_on        DATE,
    wrapped_key       BLOB NOT NULL,           -- per-file data key, wrapped with the master key
    created_at        DATETIME NOT NULL
);
CREATE INDEX idx_documents_user ON documents(user_id);
CREATE INDEX idx_documents_sha ON documents(sha256);
CREATE INDEX idx_documents_phash ON documents(phash);

-- Reminders can point at an application or a document (for expiry), so they come after both tables.
CREATE TABLE reminders (
    id              TEXT PRIMARY KEY,
    user_id         TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    application_id  TEXT REFERENCES applications(id) ON DELETE CASCADE,
    document_id     TEXT REFERENCES documents(id) ON DELETE CASCADE,
    title           TEXT NOT NULL,
    due_at          DATETIME NOT NULL,
    sent_at         DATETIME,
    created_at      DATETIME NOT NULL
);
CREATE INDEX idx_reminders_due ON reminders(sent_at, due_at);

-- ───────────── CyberShield ─────────────
CREATE TABLE cyber_checks (
    id            TEXT PRIMARY KEY,
    user_id       TEXT REFERENCES users(id) ON DELETE CASCADE,
    kind          TEXT NOT NULL CHECK (kind IN ('message','url','qr','image','document','redaction')),
    input_masked  TEXT NOT NULL,              -- never the raw input
    verdict       TEXT NOT NULL CHECK (verdict IN ('safe','suspicious','dangerous','unknown')),
    score         INTEGER NOT NULL,
    reasons       TEXT NOT NULL DEFAULT '[]', -- JSON
    created_at    DATETIME NOT NULL
);
CREATE INDEX idx_cyber_checks_created ON cyber_checks(created_at);

-- ───────────── DocTrace ─────────────
-- Only sources registered here are ever searched. Each row records the permitted method and its terms.
CREATE TABLE doctrace_sources (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('local_folder','rss')),
    location     TEXT NOT NULL,               -- folder path or feed URL
    terms_note   TEXT NOT NULL DEFAULT '',    -- why we may use it (licence / ToS / owner permission)
    enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    last_synced  DATETIME,
    created_at   DATETIME NOT NULL
);

CREATE TABLE doctrace_items (
    id           TEXT PRIMARY KEY,
    source_id    TEXT NOT NULL REFERENCES doctrace_sources(id) ON DELETE CASCADE,
    external_ref TEXT NOT NULL,               -- file path or item link
    title        TEXT NOT NULL DEFAULT '',
    sha256       TEXT,
    phash        TEXT,
    simhash      TEXT,
    text_excerpt TEXT NOT NULL DEFAULT '',    -- first 500 chars, PII-masked
    fetched_at   DATETIME NOT NULL,
    UNIQUE (source_id, external_ref)
);
CREATE INDEX idx_doctrace_items_sha ON doctrace_items(sha256);

CREATE TABLE doctrace_monitors (
    id           TEXT PRIMARY KEY,
    user_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document_id  TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    label        TEXT NOT NULL DEFAULT '',
    is_active    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   DATETIME NOT NULL,
    UNIQUE (user_id, document_id)
);

CREATE TABLE doctrace_runs (
    id                TEXT PRIMARY KEY,
    monitor_id        TEXT NOT NULL REFERENCES doctrace_monitors(id) ON DELETE CASCADE,
    started_at        DATETIME NOT NULL,
    finished_at       DATETIME,
    sources_searched  TEXT NOT NULL DEFAULT '[]', -- JSON [{id,name,kind,items}]
    items_checked     INTEGER NOT NULL DEFAULT 0,
    matches_found     INTEGER NOT NULL DEFAULT 0,
    status            TEXT NOT NULL DEFAULT 'running' CHECK (status IN ('running','done','error')),
    error             TEXT NOT NULL DEFAULT ''
);

CREATE TABLE doctrace_matches (
    id           TEXT PRIMARY KEY,
    run_id       TEXT NOT NULL REFERENCES doctrace_runs(id) ON DELETE CASCADE,
    monitor_id   TEXT NOT NULL REFERENCES doctrace_monitors(id) ON DELETE CASCADE,
    item_id      TEXT NOT NULL REFERENCES doctrace_items(id) ON DELETE CASCADE,
    match_type   TEXT NOT NULL CHECK (match_type IN ('exact','perceptual','text')),
    score        REAL NOT NULL,              -- 1.0 = identical
    created_at   DATETIME NOT NULL,
    UNIQUE (monitor_id, item_id, match_type)
);

CREATE TABLE misuse_reports (
    id           TEXT PRIMARY KEY,
    user_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    match_id     TEXT REFERENCES doctrace_matches(id) ON DELETE SET NULL,
    document_id  TEXT REFERENCES documents(id) ON DELETE SET NULL,
    description  TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','reviewing','closed')),
    created_at   DATETIME NOT NULL
);

-- ───────────── Alerts & audit ─────────────
CREATE TABLE alerts (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind        TEXT NOT NULL,                -- doctrace_match | reminder | security
    title       TEXT NOT NULL,
    body        TEXT NOT NULL,                -- privacy-safe: no document content, no PII
    ref_type    TEXT NOT NULL DEFAULT '',
    ref_id      TEXT NOT NULL DEFAULT '',
    read_at     DATETIME,
    created_at  DATETIME NOT NULL
);
CREATE INDEX idx_alerts_user ON alerts(user_id, read_at);

CREATE TABLE audit_logs (
    id             TEXT PRIMARY KEY,
    actor_user_id  TEXT,                     -- not a FK: the log must survive account deletion
    action         TEXT NOT NULL,
    target_type    TEXT NOT NULL DEFAULT '',
    target_id      TEXT NOT NULL DEFAULT '',
    ip             TEXT NOT NULL DEFAULT '',
    user_agent     TEXT NOT NULL DEFAULT '',
    meta           TEXT NOT NULL DEFAULT '{}',
    created_at     DATETIME NOT NULL
);
CREATE INDEX idx_audit_created ON audit_logs(created_at);
CREATE INDEX idx_audit_actor ON audit_logs(actor_user_id);
