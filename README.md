# LegalEase AI — Local setup, testing and exhibition guide

LegalEase AI is a bilingual (हिन्दी / English) citizen-service app for Rajasthan. It covers
certificates, schemes, legal drafts, a notary/stamp vendor directory, CyberShield scam checks,
an encrypted document locker, DocTrace misuse monitoring, and a voice and AI assistant.

Everything runs **on your own computer**:

| Part | Technology | Where it runs |
|---|---|---|
| Backend API | Go + Gin + GORM | `http://127.0.0.1:9000` |
| Database | SQLite file | `backend/data/legalease.db` |
| Uploaded files | AES-256-GCM encrypted files | `backend/data/storage/` |
| Frontend | React + Vite + Tailwind + React Router + Axios | `http://localhost:5173` |

A demo copy also runs online (section 9): <https://digvijay165.github.io/Science-law/>.

External services (Gemini, Google Safe Browsing, RDAP) are **optional and off by default**.
The app asks the user before any of their text leaves the computer.

> **What the app does not claim**
> - Drafts are not legally valid until signed on stamp paper and notarised.
> - The app cannot notarise and cannot verify stamp papers.
> - Scheme results are estimates and never a guarantee of eligibility.
> - DocTrace searches only the sources an admin registered, and says so on every result.
> - A check that could not run shows as grey **"Not checked"**, never as green.

---

## 1. Install the tools (once)

| Tool | Version | Check it with |
|---|---|---|
| Go | 1.23 or newer | `go version` |
| Node.js | 20.19+ or 22.12+ | `node --version` |
| Git (optional) | any | `git --version` |

Download Go from <https://go.dev/dl/> and Node.js LTS from <https://nodejs.org/>.
Nothing else is required. Tesseract, ClamAV, Ollama, Whisper and Piper are optional extras
(see section 6).

---

## 2. First-time setup

Open **PowerShell** in the `legalease-ai` folder.

### 2.1 Backend

```powershell
cd backend
```

```powershell
Copy-Item .env.example .env
```

Generate two secrets. Run each command and paste its output into `.env`:

```powershell
[Convert]::ToBase64String((1..48 | ForEach-Object { Get-Random -Max 256 }))
```
→ `JWT_SECRET=`

```powershell
[Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Max 256 }))
```
→ `MASTER_KEY=`

Then set `ADMIN_EMAIL` and `ADMIN_PASSWORD` in `.env`. The password needs 10+ characters,
including a letter and a digit.

> Back up `MASTER_KEY` somewhere safe, separate from the `data` folder. Without it,
> stored documents cannot be decrypted.

Load the content (Rajasthan certificates, schemes and templates) and create the admin account:

```powershell
go run ./cmd/seed
```

Load the **synthetic exhibition data**: demo accounts, directory listings, applications,
a DocTrace source and the `demo-files/` folder:

```powershell
go run ./cmd/demo
```

Start the API and leave this window open:

```powershell
go run ./cmd/api
```

### 2.2 Frontend

Open a **second** PowerShell window in `legalease-ai`:

```powershell
cd frontend
```

```powershell
npm install
```

```powershell
npm run dev
```

Open <http://localhost:5173>. The Vite dev server forwards every `/api` request to the Go
server, so the browser only talks to one address and no CORS setup is needed.

### 2.3 Everyday start

Next time, run `go run ./cmd/api` in `backend` and `npm run dev` in `frontend`. Seed and demo
only need to run once. Running them again is safe and creates no duplicates. They only **add**
items that are missing; they do not overwrite existing ones.

---

## 3. Accounts

| Role | Email | Password | Opens on |
|---|---|---|---|
| Admin | the `ADMIN_EMAIL` you set | the `ADMIN_PASSWORD` you set | `/admin` |
| Citizen (demo) | `citizen@demo.legalease.local` | `DEMO_PASSWORD` (default `Demo-pass-2026`) | `/dashboard` |
| Notary (demo) | `notary@demo.legalease.local` | same | `/notary` |
| Stamp vendor (demo) | `vendor@demo.legalease.local` | same | `/vendor` |

All demo names, licences, phone numbers (`90000000xx`) and documents are **synthetic** and
marked as such. Change `DEMO_PASSWORD` in `.env` before `go run ./cmd/demo` if the computer
is shared.

---

## 4. Files you will work with

### Configuration

| File | What it is |
|---|---|
| `backend/.env` | Real settings and secrets. **Never commit or share it.** |
| `backend/.env.example` | Template with every setting explained. No secrets. |
| `frontend/.env.example` | Only `VITE_BACKEND_URL`. The frontend never holds keys. |
| `frontend/vite.config.js` | Dev server port, `/api` proxy and test settings |

### Content, editable without code

| File | What it is |
|---|---|
| `backend/content/rajasthan.json` | Districts, certificates, schemes and draft templates. Re-run `go run ./cmd/seed` to add **new** entries. Seed skips entries whose slug already exists, so to change an existing one, reset the data (section 8) or use the admin API. |
| `backend/content/gov_domains.txt` | Official government domains used by the website checker |

### Frontend code (`frontend/src`)

| Path | What it is |
|---|---|
| `main.jsx`, `App.jsx` | App start-up and the list of all routes (pages) |
| `lib/api.js` | **The only place that calls the backend.** Handles tokens, refresh and errors. |
| `lib/validate.js` | Form rules (email, phone, password, URL…), with messages in both languages |
| `lib/nav.js` | Menu items and which roles see them |
| `lib/quickhelp.js` | Keyword answers that work with no AI configured |
| `context/LangContext.jsx` | Hindi/English switch: `L('English', 'हिन्दी')` |
| `context/AuthContext.jsx` | Logged-in user, login, logout, selected state |
| `context/CapabilitiesContext.jsx` | Which optional services are on (AI, OCR, virus scan…) |
| `components/ui.jsx` | Buttons, cards, fields, alerts, tabs, file picker |
| `components/StatusBadge.jsx` | **Every status colour in one place.** Green is only for real positive results. |
| `components/Layout.jsx` | Header, side menu, mobile drawer, footer |
| `pages/…` | One file per screen (see the table below) |

| Page | File | Route |
|---|---|---|
| Landing | `pages/Landing.jsx` | `/` |
| Login / Register | `pages/auth/Login.jsx`, `Register.jsx` | `/login`, `/register` |
| State selection | `pages/SelectState.jsx` | `/select-state` |
| User dashboard | `pages/Dashboard.jsx` | `/dashboard` |
| Certificate finder | `pages/gov/Certificates.jsx`, `CertificateDetail.jsx` | `/certificates` |
| Schemes & eligibility | `pages/gov/Schemes.jsx`, `SchemeDetail.jsx` | `/schemes` |
| AI legal assistant | `pages/Assistant.jsx` | `/assistant` |
| Legal document generator | `pages/gov/Drafts.jsx` | `/drafts` |
| Notary & stamp vendor directory | `pages/gov/Directory.jsx` | `/directory` |
| Stamp & QR verification | `pages/cyber/Verify.jsx` | `/verify` |
| CyberShield dashboard | `pages/cyber/CyberHome.jsx` | `/cyber` |
| Fake government website checker | `pages/cyber/Website.jsx` | `/cyber/website` |
| Fake document / image analysis | `pages/cyber/DocumentCheck.jsx` | `/cyber/document` |
| Malware scanning | `pages/cyber/Malware.jsx` | `/cyber/malware` |
| Hide personal numbers (redaction) | `pages/cyber/Redact.jsx` | `/cyber/redact` |
| DocTrace monitoring | `pages/docs/DocTrace.jsx` | `/doctrace` |
| Document integrity verification | `pages/docs/Integrity.jsx` | `/integrity` |
| Document misuse reporting | `pages/docs/Reports.jsx` | `/reports` |
| Secure document locker | `pages/docs/Locker.jsx` | `/locker` |
| Application tracker | `pages/gov/Applications.jsx` | `/applications` |
| Voice assistant | `pages/Voice.jsx` | `/voice` |
| Admin dashboard | `pages/admin/*.jsx` | `/admin` |
| Notary / vendor dashboard | `pages/partner/PartnerDashboard.jsx` | `/notary`, `/vendor` |

### Backend code

See [`backend/README.md`](backend/README.md) for the full API reference, the module layout,
the security controls and the database.

**How to add a page:** create `pages/MyPage.jsx`, add a `<Route>` in `App.jsx` and a menu
item in `lib/nav.js`. Call the backend with `api.get('/…')` from `lib/api.js`, and write
every label as `L('English', 'हिन्दी')`.

---

## 5. Testing

### Automated tests

Backend: 13 test packages, including an end-to-end API test, security, encryption,
scanners, DocTrace, schemes and AI consent.

```powershell
cd backend
```

```powershell
go test ./...
```

Frontend: form rules, quick help, error handling, and a check that no "not checked" or
"failed" status can ever be shown in green.

```powershell
cd frontend
```

```powershell
npm test
```

Production build check:

```powershell
npm run build
```

### Manual checklist (about 10 minutes)

1. **Language:** press the हिन्दी/English button in the header. Every page switches, and the choice is remembered.
2. **Mobile:** narrow the browser window (or press F12 and pick a phone size). The menu becomes a ☰ drawer.
3. **Validation:** on Register, submit an empty form. Messages appear under each field, in the current language.
4. **Backend down:** stop `go run ./cmd/api`. Pages show a red "Cannot reach the LegalEase server" box with a Retry button, not a blank screen.
5. **No false success:** in the Locker, the demo document shows *Virus scan: Not checked – service unavailable* when ClamAV is not installed.
6. **Roles:** as the citizen, open `/admin`. Access is refused. The backend refuses it too (`403`), not just the menu.
7. **AI off:** with no AI configured, the Assistant still answers with quick help and links, and says that AI is off.

---

## 6. Optional integrations

All are free. Each one is off until you set it up, and the app tells the user when it is off.

| Feature | What to install or get | Where to set it | Leaves this computer? |
|---|---|---|---|
| Local AI answers | [Ollama](https://ollama.com), then `ollama pull llama3.2` | Admin → AI settings: provider *Ollama*, URL `http://127.0.0.1:11434`, model `llama3.2` | No |
| Cloud AI answers | Free **Gemini API key** from Google AI Studio | Admin → AI settings (key is encrypted and never shown again). Tick *Allow services outside this computer*. | Yes. Masked text only, after the user agrees each time. |
| Other free LLMs | Any OpenAI-compatible server (LM Studio, llama.cpp, vLLM) | Admin → AI settings: *OpenAI-compatible server* | Only if the URL is not localhost |
| Speech-to-text | A Whisper server with `/v1/audio/transcriptions` (e.g. faster-whisper-server) | Admin → AI settings → Voice | No, if it runs locally |
| Text-to-speech | Piper HTTP server. Without it, the browser's own voice is used. | Admin → AI settings → Voice | No |
| OCR (reading text from images) | [Tesseract](https://github.com/UB-Mannheim/tesseract/wiki) with the **Hindi** language pack. Poppler is needed for PDFs. | On `PATH`, or `TESSERACT_PATH` / `PDFTOPPM_PATH` in `.env` | No |
| Virus scanning | ClamAV, running `clamd` on `127.0.0.1:3310` | `CLAMAV_ADDR=127.0.0.1:3310` in `.env` | No |
| Known-bad link list | Free Google Safe Browsing API key | `SAFE_BROWSING_API_KEY` in `.env` | Yes, the full link being checked |
| Domain age | none | `RDAP_ENABLED=true` in `.env` | Yes, the domain name |
| Official stamp paper, DigiLocker or application status | **Needs official government API access.** Not connected. | — | — |

After changing `.env`, restart the API. AI settings saved in the admin dashboard apply
immediately and override the `AI_*`, `STT_*` and `TTS_*` values in `.env`.

---

## 7. Privacy

- The API listens on `127.0.0.1` only. Other devices on the network cannot reach it unless you change `HTTP_ADDR`.
- Documents are encrypted at rest, and only their owner can download them.
- Aadhaar, PAN, phone numbers and emails are masked before any text is sent to an AI provider.
- External AI is blocked unless an admin allows it, and the user ticks a consent box for each request.
- Browser speech recognition (Chrome) sends audio to the browser vendor, so the Voice page asks first. Typing always works.
- The access token lives in memory. The refresh token lives in `sessionStorage` and is cleared when the tab closes.
- API keys stay on the server. The admin screen can set or remove a key, but no screen can read one back.

---

## 8. Exhibition demonstration workflow (about 15 minutes)

Before visitors arrive:
1. Start both servers (section 2.3).
2. Open <http://localhost:5173>.
3. Keep `backend/demo-files/` open in File Explorer.
4. Switch the language to Hindi.

| # | Show this | Steps | Point to make |
|---|---|---|---|
| 1 | **Landing and state** | Open the home page, then *State* → Rajasthan | Simple Hindi-first interface, works offline on a laptop |
| 2 | **Certificate finder** | Certificates → *Income Certificate* | Documents, steps and the official e-Mitra link. Shows "Not yet verified" until an admin checks it. |
| 3 | **Scheme eligibility** | Schemes → age 45, occupation Farmer → *Check schemes* | Every criterion shows pass / fail / unknown with a reason. It never says "guaranteed". |
| 4 | **Scam message check** | CyberShield → paste message 1 from `scam-messages.txt`, then message 6 | KYC/OTP scam is flagged red with reasons. The genuine message is not. |
| 5 | **Fake website** | Website checker → `http://sso.rajasthan.gov.in.login-verify.xyz` | "Real domain" is `login-verify.xyz`, not rajasthan.gov.in. The site is never opened. |
| 6 | **QR codes** | Stamp & QR → QR → upload `qr-upi-refund-SCAM-example.png`, then `qr-official-pmkisan.png` | "Scanning a QR never gives you money". The official link is recognised. |
| 7 | **Stamp paper honesty** | Stamp & QR → Stamp tab | Says plainly that official verification is not connected and how to verify through the treasury / e-stamping channel |
| 8 | **Log in as citizen** | `citizen@demo.legalease.local` | Dashboard with alerts, upcoming dates and the locker |
| 9 | **Secure locker** | Locker → upload `sample-income-certificate-SYNTHETIC.png` | Encrypted, SHA-256 fingerprint, duplicate detection. Virus scan shows grey "Not checked" if ClamAV is not installed. |
| 10 | **Integrity** | Integrity → *Compare a copy* → choose the locker file and upload `leaked-copy-SYNTHETIC.jpg` | Red "Changed / different": the copy is not byte-identical |
| 11 | **DocTrace** | DocTrace → *Search now* on "My income certificate (demo)" | Finds the resized leaked copy (~90% similar) and lists exactly which sources were searched |
| 12 | **Report misuse** | Click *Report misuse* on the match → describe → submit | Next steps plus the 1930 / cybercrime.gov.in links |
| 13 | **Hide numbers** | Hide personal numbers → paste text containing a 12-digit Aadhaar-like number | Masked before sharing |
| 14 | **Draft generator** | Drafts → *Affidavit* → fill → download | Watermarked "DRAFT – NOT LEGALLY VALID" |
| 15 | **Voice** | Voice → pick हिन्दी → mic (or type) "आय प्रमाण पत्र कैसे बनवाएं" | Works with no AI at all, using keyword help. Answer is read aloud with the browser voice. |
| 16 | **Notary dashboard** | Sign out → `notary@demo.legalease.local` | Listing is "Pending" and not visible to citizens until verified |
| 17 | **Admin** | Sign out → admin account | Overview (honest service status), Verification queue (approve the notary), AI settings (keys write-only), DocTrace sources, Audit log of everything just done |
| 18 | **Back in Directory** | Directory | The approved notary now appears |

To reset the demo afterwards, stop the API, delete `backend/data/`, then run `seed` and
`demo` again. This deletes all local data, including any real uploads.

---

## 9. Putting it online (GitHub Pages + Render)

Live demo: **<https://digvijay165.github.io/Science-law/>**

The local install above is the default. The online copy uses two free hosts:
- **GitHub Pages** serves the React frontend. GitHub only hosts static files, so it cannot run the backend.
- **Render** (free plan) runs the Go backend in a container.

> **The online copy is a demo, not a service.** Render's free plan has no permanent disk: the
> database and every uploaded file are deleted whenever the server restarts, redeploys or wakes
> up. Each start loads the content and the synthetic demo data again. A yellow banner on every
> page tells visitors not to upload real documents. Never use it for real people's documents.
>
> For permanent storage you need a paid Render instance: in [`render.yaml`](render.yaml) set
> `plan: starter` and add `disk: { name: legalease-data, mountPath: /app/data, sizeGB: 1 }`.
> Then also copy `MASTER_KEY` somewhere safe, because without it stored documents cannot be decrypted.

### 9.1 Backend on Render

1. Sign in at <https://render.com> with GitHub.
2. Click **New → Blueprint** and choose this repository. Render reads [`render.yaml`](render.yaml).
3. When asked, fill in:
   - `ADMIN_EMAIL`: the admin login.
   - `ADMIN_PASSWORD` and `DEMO_PASSWORD`: at least 10 characters with a letter and a digit.
     Easiest is Render's **Generate** button. `DEMO_PASSWORD` must not be the README default
     (`Demo-pass-2026`), because that one is public.
   - `CORS_ORIGINS`: the address the frontend is served from, exactly, with no path and no
     trailing `/`. For GitHub Pages that is `https://<github-user>.github.io`.
4. Click **Apply**. The first build takes a few minutes.
5. Open `https://<your-service>.onrender.com/api/v1/health`. It should show `{"status":"ok"}`.

To read the passwords later, open Render → your service → **Environment** and click the eye icon.
`ADMIN_PASSWORD` is for the admin account; `DEMO_PASSWORD` is for the demo citizen, notary and
vendor accounts (section 3).

What the container does ([`backend/Dockerfile`](backend/Dockerfile), [`docker-entrypoint.sh`](backend/docker-entrypoint.sh)):
- On every start it runs `seed` (content and admin account), loads the synthetic demo data when
  `LOAD_DEMO_DATA=true`, then starts the API on Render's `PORT`.
- If `ADMIN_PASSWORD` is too short, `seed` fails and the deploy shows "Exited with status 1".
  The deploy log then says `seed failed: password must be 10 to 128 characters`.
- It includes Tesseract (English and Hindi) and Poppler, so OCR works online.
- It runs as a non-root user.
- `TRUSTED_PROXY_HOPS=1` makes rate limits and audit logs use the visitor's IP instead of
  Render's proxy. After the first login, check Admin → Audit log: the IP column should show your
  own public IP. If it shows a proxy address, change the value in Render → Environment.
- The free instance sleeps after 15 minutes without visitors. The first visit after that takes
  about a minute, and the site shows a "waking up" message meanwhile.

### 9.2 Frontend on GitHub Pages

The workflow [`.github/workflows/pages.yml`](.github/workflows/pages.yml) runs the frontend
tests, builds the site and publishes it. It runs on every push to `main` that changes
`frontend/`, and can be started by hand under **Actions → Deploy frontend to GitHub Pages → Run workflow**.

Setting it up once in your own copy of the repository:

1. On GitHub, open **Settings → Pages** and set **Source** to **GitHub Actions**. Or from PowerShell:

   ```powershell
   gh api -X POST repos/<github-user>/<repo>/pages -f build_type=workflow
   ```
2. In `pages.yml`, set `VITE_API_BASE` to `https://<your-service>.onrender.com/api/v1`.
   It is a public address, not a secret.
3. Push to `main`. The site appears at `https://<github-user>.github.io/<repo>/`.
4. Put `https://<github-user>.github.io` into Render's `CORS_ORIGINS` (step 9.1.3).

What the build sets:

| Setting | Value | Why |
|---|---|---|
| `VITE_BASE` | `/<repo>/` | Pages serves the site from a sub-path; asset links and page routes use it. |
| `VITE_API_BASE` | Render API address | The browser calls the backend directly. Also switches privacy wording to "stored encrypted on the LegalEase server" instead of "on this computer". |
| `VITE_DEMO_MODE` | `true` | Shows the "demo only, do not upload real documents" banner. |

Pages has no rewrite rules, so the workflow copies `index.html` to `404.html`. Opening a link
such as `/Science-law/login` directly then still shows the app. The browser receives HTTP status
404 for such links, but the page works normally.

---

## 10. Troubleshooting

| Problem | Fix |
|---|---|
| "Cannot reach the LegalEase server" | Is `go run ./cmd/api` running? Is port 9000 free? |
| `npm install` fails with ERESOLVE | Use Node 20.19+ or 22.12+, delete `node_modules`, try again |
| Login says "Too many attempts" | Login is rate-limited and locks after repeated failures. Wait 15 minutes, or restart the API in development. |
| Port 5173 is busy | `npm run dev -- --port 5174` |
| Online: every page says "The LegalEase server is not responding" | Wait a minute and reload: the free Render instance may be waking up. If it stays, open `https://<your-service>.onrender.com/api/v1/health`. If that works, check that `VITE_API_BASE` in `pages.yml` ends in `/api/v1` and that Render's `CORS_ORIGINS` is exactly `https://<github-user>.github.io` (no path, no trailing `/`). `VITE_API_BASE` is baked in at build time, so re-run the Pages workflow after changing it. |
| Online: Render deploy fails with "Exited with status 1" | Open the deploy log. `seed failed: password must be 10 to 128 characters` means `ADMIN_PASSWORD` is too short: replace it in Render → Environment (the **Generate** button works). |
| Online: accounts or uploads disappeared | Expected on the free plan: every restart wipes the data and reloads the demo data (section 9). |
| Online: page is blank or unstyled on GitHub Pages | `VITE_BASE` must be `/<repo>/` with both slashes; the workflow sets it from the repository name. |
| `JWT_SECRET` / `MASTER_KEY` error at start | Both are required in `backend/.env` (section 2.1) |
| Microphone does nothing | Allow microphone access in the browser. On Firefox, use typing. |
