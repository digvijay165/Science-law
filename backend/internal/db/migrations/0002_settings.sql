-- Runtime settings changed by administrators (e.g. the AI provider).
-- Secret values (API keys) are stored only as AES-256-GCM ciphertext inside `value`, never in plain text.
CREATE TABLE app_settings (
    key         TEXT PRIMARY KEY,
    value       TEXT NOT NULL,
    updated_by  TEXT REFERENCES users(id) ON DELETE SET NULL,
    updated_at  DATETIME NOT NULL
);
