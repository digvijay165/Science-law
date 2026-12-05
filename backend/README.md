# LegalEase AI — Backend (Part 2)

A modular-monolith REST API in **Go + Gin + GORM + SQLite** for the LegalEase AI platform:
government services, legal drafts, secure document storage, CyberShield scam checks, DocTrace
document-misuse monitoring and a scheme finder. Bilingual (English / हिन्दी), Rajasthan first.

> **Honesty rules built into the code**
> - Drafts carry a server-added "DRAFT – NOT A LEGALLY VALID DOCUMENT" watermark at the top and bottom. The platform never notarises and never verifies stamp papers.
> - Scheme matching returns `potentially_eligible`, `check_with_department` or `not_eligible`. It never says "eligible".
> - Seed data is loaded as `unverified` until an admin checks the official source.
> - Integrations that are not installed report `not_configured` / `unavailable`. A missing virus scanner never reports a file as "clean", and missing OCR never returns empty text as success.
> - DocTrace only searches sources an admin registered, and every run states its coverage. It does not crawl the web.

---

## 1. Quick start (Windows, PowerShell)

Requires **Go 1.23+** (built and tested with Go 1.27). Nothing else is needed for the core API: the SQLite driver is pure Go.

```powershell
cd legalease-ai\backend
Copy-Item .env.example .env
```

Generate the two required secrets and paste them into `.env`:

```powershell
[Convert]::ToBase64String((1..48 | ForEach-Object { Get-Random -Max 256 }))   # JWT_SECRET
```

```powershell
[Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Max 256 }))   # MASTER_KEY
```

Set `ADMIN_EMAIL` and `ADMIN_PASSWORD` in `.env` too (password: 10+ characters, with a letter and a digit). Then load the content and create the admin:

```powershell
go run ./cmd/seed
```

Start the server:

```powershell
go run ./cmd/api
```

The API listens on `http://127.0.0.1:9000/api/v1` (localhost only by default). Check it:

```powershell
curl.exe http://127.0.0.1:9000/api/v1/health
```

Run all tests:

```powershell
go test ./...
```

> **Back up `MASTER_KEY` separately.** Every stored document is encrypted with a key wrapped by it. If you lose it, the documents cannot be recovered.

---

## 2. Folder structure

```
backend/
├── cmd/
│   ├── api/            main.go (server, graceful shutdown), dotenv.go
│   └── seed/           loads content/rajasthan.json, creates the first admin
├── content/
│   ├── rajasthan.json  starter states, districts, certificates, schemes, templates (UNVERIFIED)
│   └── gov_domains.txt official government domain allowlist
├── internal/
│   ├── app/            wiring: routes, middleware order, background workers (+ end-to-end test)
│   ├── config/         environment variables, validated at start-up
│   ├── db/             SQLite open + embedded SQL migrations (migrations/0001_init.sql = schema)
│   ├── models/         GORM structs, one per table
│   ├── security/       Argon2id, JWT, refresh tokens, SSRF-safe HTTP client
│   ├── middleware/     request id, logging, recovery, secure headers, CORS, body limit, rate limits, auth, RBAC
│   ├── httpx/          bilingual error type, JSON envelope, binding helpers
│   ├── audit/          audit log writer
│   ├── ai/             provider-independent AI interfaces + Ollama / Gemini / OpenAI-compatible / Noop
│   ├── platform/
│   │   ├── storage/    AES-256-GCM envelope encryption, quarantine, safe keys
│   │   ├── scanner/    ClamAV clamd INSTREAM client
│   │   ├── ocr/        Tesseract CLI adapter (+ pdftoppm for PDFs)
│   │   ├── imaging/    perceptual hash (pHash), error level analysis (ELA)
│   │   ├── textsim/    SimHash + shingle Jaccard text similarity
│   │   └── pii/        Aadhaar/PAN/phone/... detection, text and image redaction
│   └── modules/
│       ├── auth/        register, login, refresh, logout, profile, account deletion
│       ├── govlegal/    certificates, templates & drafts, directory, applications, reminders
│       ├── documents/   secure upload, OCR, integrity, compare, expiry reminders
│       ├── cybershield/ message / URL / QR / document checks, redaction
│       ├── doctrace/    sources, monitors, matching runs, misuse reports
│       ├── schemes/     scheme search, eligibility rules, matching
│       └── admin/       health, AI assistant, alerts, audit, users, integrations, backup, retention
└── data/               created at run time (database, encrypted files, backups) — git-ignored
```

---

## 3. Database

Schema source of truth: [`internal/db/migrations/0001_init.sql`](internal/db/migrations/0001_init.sql). It is applied automatically at start-up and tracked in `schema_migrations`. GORM `AutoMigrate` is not used, so moving to PostgreSQL is a reviewable SQL change.

| Area | Tables |
|---|---|
| Identity | `users`, `refresh_tokens`, `audit_logs` |
| Reference | `states`, `districts` |
| Gov & legal | `certificates`, `certificate_documents`, `certificate_steps`, `legal_templates`, `drafts`, `directory_listings`, `applications`, `reminders` |
| Schemes | `schemes`, `scheme_documents` |
| Documents | `documents` |
| CyberShield | `cyber_checks` (masked input only) |
| DocTrace | `doctrace_sources`, `doctrace_items`, `doctrace_monitors`, `doctrace_runs`, `doctrace_matches`, `misuse_reports` |
| Notifications | `alerts` |

All IDs are UUID text. Bilingual content uses `*_en` / `*_hi` columns. Enumerations are enforced with `CHECK` constraints, and foreign keys are on (`PRAGMA foreign_keys=1`).

---

## 4. Modules: what they do and how to try them

The examples use `curl.exe` from PowerShell. Set a base URL first:

```powershell
$B = "http://127.0.0.1:9000/api/v1"
```

Every response is `{ "data": ..., "meta": { "requestId": ... } }` or `{ "error": { "code", "en", "hi" } }`.

### 4.1 Auth & RBAC (`internal/modules/auth`)

- Passwords: **Argon2id** (64 MiB, t=3, PHC string).
- Access tokens: **JWT HS256, 15 min**.
- Refresh tokens: opaque, stored only as a SHA-256 hash, **rotated on every use**. Reusing an old one revokes the whole session family.
- Brute force: **5 failed logins lock the account for 15 minutes**, and auth routes have a strict per-IP rate limit.
- Roles: `user`, `admin`, `notary`, `vendor`. Self-registration can choose `user`, `notary` or `vendor`, never `admin`. Routes are deny-by-default with `RequireRoles`, and every user-owned query also filters by `user_id`.

```powershell
curl.exe -s -X POST "$B/auth/register" -H "Content-Type: application/json" -d '{\"email\":\"ravi@example.com\",\"password\":\"ravi-pass-2026\",\"fullName\":\"Ravi\",\"preferredLang\":\"hi\"}'
```

```powershell
$T = (curl.exe -s -X POST "$B/auth/login" -H "Content-Type: application/json" -d '{\"email\":\"ravi@example.com\",\"password\":\"ravi-pass-2026\"}' | ConvertFrom-Json).data.accessToken
```

```powershell
curl.exe -s "$B/me" -H "Authorization: Bearer $T"
```

Other routes:

- `POST /auth/refresh {refreshToken}` and `POST /auth/logout {refreshToken}`.
- `PATCH /me`.
- `DELETE /me {password}`: deletes the account, its documents and its encrypted files.

### 4.2 Government & legal (`internal/modules/govlegal`)

| Method | Path | Who |
|---|---|---|
| GET | `/states`, `/states/RJ/districts` | public |
| GET | `/certificates?state=RJ&q=income`, `/certificates/:id-or-slug` | public |
| GET | `/templates`, `/templates/:id-or-slug` | public |
| POST/GET/DELETE | `/drafts`, `/drafts/:id` | user |
| GET | `/directory?kind=notary&state=RJ&districtId=...`, `/directory/:id` | public (verified only; `kind` is `notary` or `stamp_vendor`). Admins use `GET /admin/directory` (same filters) to see pending and rejected listings |
| GET/PUT | `/directory/me` | notary, vendor (an edit sends the listing back to `pending`) |
| CRUD | `/applications`, `POST /applications/:id/reminders`, `GET /reminders` | user |
| POST | `/admin/certificates`, `/admin/certificates/:id/verify`, `/admin/directory/:id/verify` | admin |

Generate a draft (inputs are validated against the template's field list; braces are rejected, so user text cannot inject template code):

```powershell
curl.exe -s -X POST "$B/drafts" -H "Authorization: Bearer $T" -H "Content-Type: application/json" -d '{\"templateId\":\"self-declaration\",\"lang\":\"en\",\"inputs\":{\"name\":\"Ravi Kumar\",\"relation\":\"S/o Mohan Lal\",\"address\":\"Jaipur\",\"purpose\":\"scholarship\",\"declaration\":\"My family income is below 2.5 lakh.\",\"date\":\"05-12-2026\"}}'
```

Track an application. An `expectedBy` date creates a reminder automatically, and due reminders become in-app alerts:

```powershell
curl.exe -s -X POST "$B/applications" -H "Authorization: Bearer $T" -H "Content-Type: application/json" -d '{\"title\":\"Income certificate\",\"department\":\"e-Mitra\",\"referenceNo\":\"RJ123\",\"status\":\"submitted\",\"expectedBy\":\"2026-12-20\"}'
```

### 4.3 Documents (`internal/modules/documents`)

The upload pipeline:

1. Size cap (`MAX_UPLOAD_MB`).
2. **Type sniffed from the file's bytes**, not its name. Allowed: PDF, JPEG, PNG, WebP.
3. The file is written to a **quarantine** directory with a random name.
4. **ClamAV scan**.
5. **SHA-256** hash, then a **duplicate check** per user.
6. **Metadata** extraction (EXIF / PDF info) and a **perceptual hash**.
7. **AES-256-GCM** encryption with a per-file key, wrapped by `MASTER_KEY`, stored under `data/storage/objects`.
8. **OCR** in a background worker. The text is also stored encrypted.

The client's file name is only kept as a cleaned label, so it can never become a path.

```powershell
curl.exe -s -X POST "$B/documents" -H "Authorization: Bearer $T" -F "file=@C:\path\to\income-certificate.pdf"
```

| Method | Path | Purpose |
|---|---|---|
| GET | `/documents`, `/documents/:id` | list / details (owner only, others get 404) |
| GET | `/documents/:id/download` | decrypted file, `Content-Disposition: attachment` |
| GET | `/documents/:id/text?masked=false` | OCR text; Aadhaar/PAN/etc. masked unless the owner passes `masked=false` |
| GET | `/documents/:id/integrity` | re-decrypts and re-hashes the stored file (AEAD + SHA-256) |
| POST | `/documents/:id/compare` (multipart `file`) | is this copy identical / visually similar / textually similar? |
| POST | `/documents/hash` (multipart `file`) | SHA-256 only, nothing stored |
| PATCH | `/documents/:id {category, expiresOn}` | sets expiry → reminders 30, 7 and 1 day before |
| DELETE | `/documents/:id` | removes the row and the encrypted object |

### 4.4 CyberShield (`internal/modules/cybershield`)

All CyberShield routes are public, so citizens can check without an account. Stored check records keep **masked** input only.

| Method | Path | Body |
|---|---|---|
| POST | `/cyber/message` | `{text, useAi?}`. Hindi + English scam rules, plus every link inside is checked |
| POST | `/cyber/url` | `{url}`. The link is **never opened** (`"fetched": false`) |
| GET | `/cyber/domain?host=...` | official-domain check against `content/gov_domains.txt` |
| POST | `/cyber/qr` | multipart `file` or JSON `{payload}`. Decodes the QR; UPI pay/collect/refund tricks, links, Wi-Fi |
| POST | `/cyber/document` | multipart `file`. Image: EXIF editing software, ELA tamper hints. PDF: JavaScript, launch actions, embedded files, incremental edits |
| POST | `/cyber/redact/text` | `{text}`. Masks Aadhaar (Verhoeff-checked), VID, PAN, phone, email, IFSC, account, card (Luhn), OTP, voter ID, passport, DOB |
| POST | `/cyber/redact/image` | multipart `file`. Blacks out identifiers found by OCR (needs Tesseract) |

```powershell
curl.exe -s -X POST "$B/cyber/message" -H "Content-Type: application/json" -d '{\"text\":\"Aapka bijli connection aaj raat kat jayega. Turant call karein 9876543210 ya http://bijli-bill-update.top\"}'
```

```powershell
curl.exe -s -X POST "$B/cyber/url" -H "Content-Type: application/json" -d '{\"url\":\"http://sso.rajasthan.gov.in.login-verify.xyz\"}'
```

```powershell
curl.exe -s -X POST "$B/cyber/qr" -H "Content-Type: application/json" -d '{\"payload\":\"upi://pay?pa=refund.desk@okaxis&pn=Refund&am=4999&tn=refund\"}'
```

Document analysis gives **hints, not proof**. A high score means "get it checked at the issuing office". A low score does not mean the document is genuine.

### 4.5 DocTrace (`internal/modules/doctrace`)

DocTrace finds copies of **your** documents in **sources an admin has registered and is allowed to use**:

- `local_folder`: a folder on this machine, e.g. files received in a complaint.
- `rss`: a public RSS/Atom feed, fetched only if `robots.txt` allows it. Only the feed is read, through the SSRF-safe client. Linked pages are not followed.

Each monitor run compares your document with the indexed items in three ways:

- **Exact**: SHA-256.
- **Visual**: pHash Hamming distance ≤ 10.
- **Text**: SimHash distance ≤ 8, confirmed by shingle Jaccard.

The run stores timestamped matches and a **coverage statement** (sources and item counts searched). Alerts say only "possible copy found in source X". They never include the document or its text.

```powershell
curl.exe -s -X POST "$B/doctrace/monitors" -H "Authorization: Bearer $T" -H "Content-Type: application/json" -d '{\"documentId\":\"<doc-id>\",\"label\":\"my marksheet\"}'
```

```powershell
curl.exe -s -X POST "$B/doctrace/monitors/<monitor-id>/run" -H "Authorization: Bearer $T"
```

Other routes:

- User:
  - `GET /doctrace/sources`
  - `GET /doctrace/monitors`, `GET /doctrace/monitors/:id/runs`
  - `GET /doctrace/runs/:id`
  - `POST /doctrace/reports {matchId|documentId, description}` to report misuse
- Admin:
  - `POST /admin/doctrace/sources {name, kind, location, termsNote}`
  - `PATCH /admin/doctrace/sources/:id`
  - `POST /admin/doctrace/sources/:id/sync`
  - `GET /admin/doctrace/reports`, `PATCH /admin/doctrace/reports/:id`

A scheduler re-runs all active monitors every `DOCTRACE_INTERVAL`.

> DocTrace **cannot** search the whole internet, social media, messaging apps or private sites. A "no match" result means "not found in the listed sources", nothing more.

### 4.6 Scheme finder (`internal/modules/schemes`)

| Method | Path | Notes |
|---|---|---|
| GET | `/schemes?state=RJ&category=scholarship&q=...&verifiedOnly=true&page=1&pageSize=20` | central schemes included; LIKE input escaped |
| GET | `/schemes/categories`, `/schemes/:id-or-slug` | includes required documents, official URL, `lastVerifiedAt`, freshness |
| POST | `/schemes/match` | profile → per-scheme status with reasons for each criterion |
| POST/PUT | `/admin/schemes`, `/admin/schemes/:id` | official URL must be on the government allowlist; a content edit resets verification |
| POST | `/admin/schemes/:id/verify` | records who verified and when |

```powershell
curl.exe -s -X POST "$B/schemes/match" -H "Content-Type: application/json" -d '{\"stateCode\":\"RJ\",\"age\":19,\"annualIncome\":200000,\"category\":\"sc\",\"educationLevel\":\"ug\",\"occupation\":\"student\"}'
```

### 4.7 AI providers (`internal/ai`)

The AI layer is built on interfaces (`TextProvider`, `SpeechToText`, `TextToSpeech`), with adapters for **Ollama** (local), **Gemini**, any **OpenAI-compatible** server (LM Studio, vLLM, llama.cpp server, Groq, …) and **Noop**. All calls go through `ai.Service`, which:

1. Refuses non-local providers unless `AI_ALLOW_EXTERNAL=true`.
2. **Masks Aadhaar, PAN, phone, account numbers etc. before any provider sees the text**, and returns the list of masked kinds.
3. Adds a safety preamble: no legal-validity claims, no notarisation, no eligibility guarantees.

Document files are never sent to an AI provider. API keys live only in the backend `.env`.

```powershell
curl.exe -s -X POST "$B/assistant/ask" -H "Content-Type: application/json" -d '{\"question\":\"How do I apply for an income certificate in Rajasthan?\",\"lang\":\"en\"}'
```

This returns **503 `ai_not_configured`** until you set a provider. For a free, fully local setup, install Ollama, run `ollama pull llama3.2`, then set:

```
AI_PROVIDER=ollama
AI_BASE_URL=http://127.0.0.1:11434
AI_MODEL=llama3.2
```

### 4.8 Admin (`internal/modules/admin`)

| Method | Path | Purpose |
|---|---|---|
| GET | `/admin/integrations` | honest status of ClamAV, Tesseract, AI, STT, TTS |
| GET | `/admin/audit?action=&userId=` | audit log (logins, uploads, role changes, deletions, verifications, …) |
| GET / PATCH | `/admin/users`, `/admin/users/:id/role`, `/admin/users/:id/active` | a role change revokes the user's refresh tokens; you cannot change your own role |
| POST | `/admin/backup` | consistent DB snapshot (`VACUUM INTO`) + copy of encrypted objects into `BACKUP_DIR/<timestamp>` |
| POST | `/admin/retention/run` | deletes guest cyber checks older than 30 days and audit logs older than 1 year |

`GET /alerts` and `POST /alerts/:id/read` are available to any signed-in user.

---

## 5. Security controls (where to find them)

| Requirement | Implementation |
|---|---|
| SQL injection | GORM parameterised queries only; `LIKE` wildcards escaped; no string-built SQL |
| CORS | explicit origin list (`CORS_ORIGINS`), `*` refused at start-up |
| Rate limiting | per-IP token bucket: general API + strict auth limiter + account lockout |
| Secure headers | CSP `default-src 'none'`, `nosniff`, `DENY` framing, `no-referrer`, HSTS in production, `Cache-Control: no-store` |
| Upload isolation | magic-byte type check, size cap, quarantine, random storage names, encrypted at rest, served only as attachments |
| Audit logs | `audit_logs` table; security events recorded with actor, IP, request ID |
| Input validation | `binding` tags on every request; unknown rule fields rejected; template input checked |
| SSRF | outbound client resolves DNS itself and refuses private, loopback, link-local and metadata IPs at dial time; host allowlist; redirect limit; the URL checker never fetches the user's link |
| Secrets | environment only; refuses to start with a short `JWT_SECRET` or bad `MASTER_KEY`; SQL logs are parameterised so user data stays out of logs |
| Data access | ownership filter on every user-owned query (other users get 404, not 403) |
| Secure storage | AES-256-GCM envelope encryption for files and OCR text; DB and storage dirs created `0700` |
| Backups & deletion | admin backup endpoint; account deletion removes rows and encrypted objects; retention job |

---

## 6. Integrations: what you need to install or obtain

| Integration | Needed for | Status without it | What you need |
|---|---|---|---|
| **ClamAV** (free) | malware scan of uploads | uploads accepted with `scanStatus: unavailable` (or rejected if `CLAMAV_REQUIRED=true`) | install ClamAV, run `clamd` with TCP enabled, set `CLAMAV_ADDR=127.0.0.1:3310` |
| **Tesseract OCR** (free) | OCR text, image redaction, DocTrace text matching | `ocrStatus: unavailable`, `/cyber/redact/image` returns 503 | install Tesseract with the **hin** language pack; set `TESSERACT_PATH` if not on PATH |
| **pdftoppm / Poppler** (free) | OCR of scanned PDFs | PDFs get `ocrStatus: unsupported` | install Poppler; set `PDFTOPPM_PATH` if not on PATH |
| **Ollama** (free, local) | AI assistant, AI scam opinion | 503 `ai_not_configured` | install Ollama, pull a model |
| **Gemini** | same, cloud | — | 🔑 **API key** (`AI_API_KEY`, free tier in Google AI Studio) **and** `AI_ALLOW_EXTERNAL=true` |
| **OpenAI-compatible** | same | — | server URL; 🔑 key if the server needs one |
| **Google Safe Browsing** | known-bad URL list | `safeBrowsing: not_checked` | 🔑 **API key** (`SAFE_BROWSING_API_KEY`, free) |
| **RDAP** (rdap.org) | domain age | age not shown | network access; set `RDAP_ENABLED=true` |
| **Speech-to-text / text-to-speech** (Bhashini or local models) | voice in Hindi | reported as `none` | interfaces exist in `internal/ai`; **Bhashini needs 🏛️ government (ULCA) registration**. Local Whisper / Piper adapters are not written yet |
| **OpenCV (gocv)** | advanced image forensics | pure-Go pHash + ELA are used | optional later adapter behind a build tag; needs OpenCV + cgo |
| **Official verification APIs** (DigiLocker, e-Mitra status, UIDAI, stamp-paper / e-stamp verification) | verifying documents and application status | not implemented | 🏛️ **official government / partner access required**. The app links users to the official portals instead |

---

## 7. Known limitations

- **Seed content is unverified starter data.** Fees and processing times are deliberately "Check at e-Mitra". A team member must open every `sourceUrl` and call the verify endpoints before showing the data as fact.
- **Encryption key model:** `MASTER_KEY` sits on the same machine as the data. This protects copied or leaked files and backups, but not a fully compromised server. For production, move the key to a KMS or HSM.
- **Rate limits are in memory** and per process. This is fine for one instance. With several instances, use a shared store such as Redis.
- **SQLite** with a single writer is right for a local prototype. For multi-user hosting, port `0001_init.sql` to PostgreSQL.
- **Detection is heuristic.** CyberShield and document analysis can miss new scams and can flag genuine items.
- **Image/PDF forensics** without OpenCV are basic (EXIF, ELA, PDF structure).

---

## 8. Tests

```powershell
go test ./...
```

```powershell
go test -cover ./...
```

| Package | What is tested |
|---|---|
| `security` | Argon2id round trip, random salt, password policy, JWT expiry, wrong secret, `alg=none`, refresh hash, private-IP blocking, SSRF client refusing loopback and non-allow-listed hosts |
| `pii` | Verhoeff/Aadhaar, Luhn, detection + redaction of every main identifier, no false Aadhaar on a bad checksum |
| `storage` | encrypt/decrypt round trip, no plaintext on disk, **tamper detection**, path-traversal keys rejected, context binding |
| `scanner` | ClamAV protocol against a fake clamd (clean / infected), unconfigured scanner never says clean |
| `ocr` | Tesseract TSV parsing, unavailable engine returns an error |
| `imaging`, `textsim` | pHash stable under resizing, different for different images; near-duplicate vs unrelated text |
| `cybershield` | official vs lookalike domains, IP / punycode / risky-TLD / shortener URLs, English + Hindi scam messages, UPI refund QR, QR decode, PDF with JavaScript |
| `schemes` | Indian number format, eligibility statuses, unknown rule names rejected |
| `govlegal` | draft watermark (en/hi), required fields, template-injection block, unknown fields, length in runes |
| `doctrace` | robots.txt parsing |
| `ai` | external provider blocked by default, PII masked before reaching the provider |
| `app` (end-to-end over HTTP) | health + secure headers, no self-registration as admin, login, refresh rotation + reuse detection, 401/403 RBAC, file type rejection, upload, duplicate detection, file-name cleaning, cross-user access → 404, integrity check, cyber endpoints, SQL-injection string in search, delete, **login rate limit**, **account lockout** |
