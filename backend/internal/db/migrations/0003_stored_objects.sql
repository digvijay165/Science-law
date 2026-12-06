-- Encrypted document files, used when the app runs on PostgreSQL (hosted). A hosting server's
-- disk is temporary, so the ciphertext is kept next to the rows that point to it.
-- With a local SQLite install the files stay on disk (STORAGE_DIR/objects) and this table is empty.
-- `data` is AES-256-GCM ciphertext only; its data key is wrapped with MASTER_KEY (documents.wrapped_key).
CREATE TABLE stored_objects (
    object_key  TEXT PRIMARY KEY,
    data        BLOB NOT NULL,
    created_at  DATETIME NOT NULL
);
