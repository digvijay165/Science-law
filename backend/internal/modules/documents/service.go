// Package documents implements the secure upload pipeline and the citizen's document locker.
//
// Upload pipeline:  size limit → type sniffing (magic bytes) → quarantine (random name, no extension)
// → ClamAV scan → SHA-256 → duplicate check → metadata + perceptual hash → AES-256-GCM encryption
// into storage → quarantine copy deleted → OCR in the background (text stored encrypted).
package documents

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
	"legalease/backend/internal/modules/cybershield"
	"legalease/backend/internal/platform/imaging"
	"legalease/backend/internal/platform/ocr"
	"legalease/backend/internal/platform/scanner"
	"legalease/backend/internal/platform/storage"
	"legalease/backend/internal/platform/textsim"
)

var AllowedTypes = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
}

var (
	ErrTooLarge   = httpx.NewError(http.StatusRequestEntityTooLarge, "file_too_large", "The file is too large.", "फ़ाइल बहुत बड़ी है।")
	ErrBadType    = httpx.NewError(http.StatusUnsupportedMediaType, "unsupported_type", "Only PDF, JPEG, PNG and WebP files are allowed.", "केवल PDF, JPEG, PNG और WebP फ़ाइलें मान्य हैं।")
	ErrInfected   = httpx.NewError(http.StatusUnprocessableEntity, "malware_detected", "This file contains malware and was deleted.", "इस फ़ाइल में मैलवेयर है, इसे हटा दिया गया।")
	ErrScannerOff = httpx.NewError(http.StatusServiceUnavailable, "scanner_unavailable", "Virus scanning is unavailable, so uploads are paused.", "वायरस जांच उपलब्ध नहीं है, इसलिए अपलोड रुके हैं।")
	ErrEmpty      = httpx.NewError(http.StatusUnprocessableEntity, "empty_file", "The file is empty.", "फ़ाइल खाली है।")
)

type Service struct {
	DB              *gorm.DB
	Store           *storage.Store
	Scanner         scanner.Scanner
	OCR             ocr.Engine
	Log             *slog.Logger
	MaxBytes        int64
	ScannerRequired bool
	ocrQueue        chan string
}

// StartWorkers launches the background OCR worker. Stop it by cancelling ctx.
func (s *Service) StartWorkers(ctx context.Context) {
	s.ocrQueue = make(chan string, 256)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case id := <-s.ocrQueue:
				s.runOCR(ctx, id)
			}
		}
	}()
	// Documents uploaded while the server was stopped (or by the demo seeder) are still "pending".
	go func() {
		var ids []string
		s.DB.Model(&models.Document{}).Where("ocr_status = ?", "pending").Limit(200).Pluck("id", &ids)
		for _, id := range ids {
			s.enqueueOCR(id)
		}
	}()
}

// SniffType identifies the file from its first bytes; the client-supplied Content-Type and
// extension are ignored because they are trivially forged.
func SniffType(data []byte) string {
	if bytes.HasPrefix(data, []byte("%PDF-")) {
		return "application/pdf"
	}
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "image/webp"
	}
	t := http.DetectContentType(data)
	if i := strings.IndexByte(t, ';'); i >= 0 {
		t = t[:i]
	}
	return t
}

type UploadResult struct {
	Document  *models.Document `json:"document"`
	Duplicate bool             `json:"duplicate"`
	Scan      scanner.Result   `json:"scan"`
	Metadata  map[string]any   `json:"metadata"`
}

// Upload runs the full pipeline. originalName is only kept for display.
func (s *Service) Upload(ctx context.Context, userID, originalName string, data []byte) (*UploadResult, error) {
	if len(data) == 0 {
		return nil, ErrEmpty
	}
	if int64(len(data)) > s.MaxBytes {
		return nil, ErrTooLarge
	}
	mime := SniffType(data)
	if _, ok := AllowedTypes[mime]; !ok {
		return nil, ErrBadType
	}
	key := storage.NewKey()
	qpath, err := s.Store.QuarantinePath(key)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(qpath, data, 0o600); err != nil {
		return nil, err
	}
	defer s.Store.RemoveQuarantined(key)

	scan := s.Scanner.Scan(ctx, data)
	switch scan.Status {
	case scanner.StatusInfected:
		return nil, ErrInfected
	case scanner.StatusUnavailable, scanner.StatusError:
		if s.ScannerRequired {
			return nil, ErrScannerOff
		}
	}

	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])

	var existing models.Document
	if err := s.DB.Where("user_id = ? AND sha256 = ?", userID, sha).First(&existing).Error; err == nil {
		return &UploadResult{Document: &existing, Duplicate: true, Scan: scan, Metadata: decodeMeta(existing.Metadata)}, nil
	}

	meta := map[string]any{"sniffedType": mime}
	var phash *string
	if strings.HasPrefix(mime, "image/") {
		img, _, err := imaging.Decode(data)
		if err != nil {
			return nil, httpx.NewError(http.StatusUnprocessableEntity, "bad_image", "The image could not be read.", "छवि पढ़ी नहीं जा सकी।")
		}
		h := imaging.HashHex(imaging.PHash(img))
		phash = &h
		if r, err := cybershield.AnalyzeImage(data); err == nil {
			for k, v := range r.Metadata {
				meta[k] = v
			}
		}
	} else {
		for k, v := range cybershield.AnalyzePDF(data).Metadata {
			meta[k] = v
		}
	}
	metaJSON, _ := json.Marshal(meta)

	wrapped, err := s.Store.SealAndStore(key, data)
	if err != nil {
		return nil, err
	}
	doc := &models.Document{
		ID: models.NewID(), UserID: userID, OriginalName: cleanName(originalName), StorageKey: key, MimeType: mime,
		SizeBytes: int64(len(data)), SHA256: sha, PHash: phash, Category: GuessCategory(originalName, ""),
		ScanStatus: string(scan.Status), ScanDetail: scan.Detail, OCRStatus: "pending", Metadata: string(metaJSON),
		WrappedKey: wrapped, CreatedAt: time.Now().UTC(),
	}
	if err := s.DB.Create(doc).Error; err != nil {
		_ = s.Store.Delete(key)
		return nil, err
	}
	s.enqueueOCR(doc.ID)
	return &UploadResult{Document: doc, Scan: scan, Metadata: meta}, nil
}

func (s *Service) enqueueOCR(id string) {
	if s.ocrQueue == nil {
		return
	}
	select {
	case s.ocrQueue <- id:
	default:
		s.Log.Warn("ocr queue full; skipping", "document", id)
	}
}

func (s *Service) runOCR(ctx context.Context, id string) {
	var doc models.Document
	if err := s.DB.First(&doc, "id = ?", id).Error; err != nil {
		return
	}
	if !s.OCR.Available() {
		s.DB.Model(&doc).Update("ocr_status", "unavailable")
		return
	}
	data, err := s.Store.Open(doc.StorageKey, doc.WrappedKey)
	if err != nil {
		s.DB.Model(&doc).Update("ocr_status", "error")
		return
	}
	mime := doc.MimeType
	if mime == "image/webp" { // tesseract cannot read WebP: convert to PNG first
		if png, err := toPNG(data); err == nil {
			data, mime = png, "image/png"
		}
	}
	text, err := s.OCR.Text(ctx, data, mime)
	switch {
	case errors.Is(err, ocr.ErrUnsupported):
		s.DB.Model(&doc).Update("ocr_status", "unsupported")
		return
	case err != nil:
		s.Log.Warn("ocr failed", "document", id, "err", err)
		s.DB.Model(&doc).Update("ocr_status", "error")
		return
	}
	enc, err := s.Store.EncryptSmall("ocr:"+doc.ID, []byte(text))
	if err != nil {
		return
	}
	sim := imaging.HashHex(textsim.SimHash(text))
	updates := map[string]any{"ocr_status": "done", "ocr_text_enc": enc, "simhash": sim}
	if doc.Category == "other" {
		updates["category"] = GuessCategory(doc.OriginalName, text)
	}
	s.DB.Model(&doc).Updates(updates)
}

// RunOCRNow processes one document synchronously (used by tests and the admin re-run endpoint).
func (s *Service) RunOCRNow(ctx context.Context, id string) { s.runOCR(ctx, id) }

// Get returns a document only if it belongs to userID (ownership check for every access).
func (s *Service) Get(userID, id string) (*models.Document, error) {
	var d models.Document
	if err := s.DB.Where("id = ? AND user_id = ?", id, userID).First(&d).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}

// Content decrypts the file. GCM authentication fails if the stored file was tampered with.
func (s *Service) Content(d *models.Document) ([]byte, error) {
	return s.Store.Open(d.StorageKey, d.WrappedKey)
}

// OCRText decrypts the stored OCR text ("" if none).
func (s *Service) OCRText(d *models.Document) (string, error) {
	if len(d.OCRTextEnc) == 0 {
		return "", nil
	}
	b, err := s.Store.DecryptSmall("ocr:"+d.ID, d.OCRTextEnc)
	return string(b), err
}

// IntegrityReport re-reads the stored file and confirms it still matches the hash taken at upload.
type IntegrityReport struct {
	DocumentID     string `json:"documentId"`
	StoredSHA256   string `json:"storedSha256"`
	ComputedSHA256 string `json:"computedSha256,omitempty"`
	ProvidedSHA256 string `json:"providedSha256,omitempty"`
	Intact         bool   `json:"intact"`
	Explanation    string `json:"explanation"`
}

func (s *Service) CheckStoredIntegrity(d *models.Document) IntegrityReport {
	rep := IntegrityReport{DocumentID: d.ID, StoredSHA256: d.SHA256}
	data, err := s.Content(d)
	if err != nil {
		rep.Explanation = "The stored file could not be decrypted: it may have been altered or damaged on disk."
		return rep
	}
	sum := sha256.Sum256(data)
	rep.ComputedSHA256 = hex.EncodeToString(sum[:])
	rep.Intact = rep.ComputedSHA256 == d.SHA256
	if rep.Intact {
		rep.Explanation = "The stored file is byte-for-byte identical to the file uploaded on " + d.CreatedAt.Format("2006-01-02") + "."
	} else {
		rep.Explanation = "The stored file no longer matches its original hash."
	}
	return rep
}

// CompareWithFile checks whether a file someone sends you is identical to your stored original.
func (s *Service) CompareWithFile(d *models.Document, data []byte) IntegrityReport {
	sum := sha256.Sum256(data)
	rep := IntegrityReport{DocumentID: d.ID, StoredSHA256: d.SHA256, ProvidedSHA256: hex.EncodeToString(sum[:])}
	rep.Intact = rep.ProvidedSHA256 == d.SHA256
	if rep.Intact {
		rep.Explanation = "Identical: this file has exactly the same bytes as your stored original."
	} else {
		rep.Explanation = "Different: even one changed byte gives a different SHA-256. This does not say which copy is genuine."
	}
	return rep
}

// Delete removes the encrypted file and the row (reminders, monitors cascade).
func (s *Service) Delete(d *models.Document) error {
	if err := s.Store.Delete(d.StorageKey); err != nil {
		return err
	}
	return s.DB.Delete(&models.Document{}, "id = ?", d.ID).Error
}

// DeleteAllForUser removes every stored file of a user (called before account deletion).
func (s *Service) DeleteAllForUser(_ context.Context, userID string) error {
	var keys []string
	if err := s.DB.Model(&models.Document{}).Where("user_id = ?", userID).Pluck("storage_key", &keys).Error; err != nil {
		return err
	}
	for _, k := range keys {
		if err := s.Store.Delete(k); err != nil {
			return err
		}
	}
	return nil
}

// GuessCategory uses simple keywords (English + Hindi) from the file name and OCR text.
func GuessCategory(name, text string) string {
	s := strings.ToLower(name + " " + text)
	rules := []struct {
		cat   string
		words []string
	}{
		{"aadhaar", []string{"aadhaar", "आधार", "uidai", "unique identification"}},
		{"pan", []string{"permanent account number", "income tax department", "pan card", "आयकर"}},
		{"voter_id", []string{"election commission", "elector", "निर्वाचन", "epic"}},
		{"driving_licence", []string{"driving licence", "driving license", "transport department", "ड्राइविंग"}},
		{"income_certificate", []string{"income certificate", "आय प्रमाण"}},
		{"caste_certificate", []string{"caste certificate", "जाति प्रमाण"}},
		{"domicile", []string{"domicile", "मूल निवास", "bonafide"}},
		{"marksheet", []string{"marksheet", "mark sheet", "अंकतालिका", "board of secondary", "university"}},
		{"birth_certificate", []string{"birth certificate", "जन्म प्रमाण"}},
		{"bank", []string{"passbook", "bank statement", "ifsc"}},
		{"property", []string{"sale deed", "registry", "rent agreement", "jamabandi", "जमाबंदी"}},
	}
	for _, r := range rules {
		for _, w := range r.words {
			if strings.Contains(s, w) {
				return r.cat
			}
		}
	}
	return "other"
}

func cleanName(n string) string {
	n = filepath.Base(strings.ReplaceAll(n, "\\", "/"))
	n = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, n)
	if !utf8.ValidString(n) || n == "" || n == "." {
		n = "document"
	}
	if len(n) > 120 {
		n = n[:120]
	}
	return n
}

func decodeMeta(s string) map[string]any {
	m := map[string]any{}
	_ = json.Unmarshal([]byte(s), &m)
	return m
}
