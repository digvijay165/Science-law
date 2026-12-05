package documents

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"legalease/backend/internal/audit"
	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
	"legalease/backend/internal/platform/imaging"
	"legalease/backend/internal/platform/pii"
)

type Handler struct {
	Svc   *Service
	Audit *audit.Logger
}

// Register mounts the locker routes on a group that already requires authentication.
func (h *Handler) Register(authed *gin.RouterGroup) {
	g := authed.Group("/documents")
	g.POST("", h.upload)
	g.GET("", h.list)
	g.POST("/hash", h.hashOnly)
	g.GET("/:id", h.get)
	g.GET("/:id/download", h.download)
	g.GET("/:id/text", h.text)
	g.GET("/:id/integrity", h.integrity)
	g.POST("/:id/compare", h.compare)
	g.PATCH("/:id", h.update)
	g.DELETE("/:id", h.remove)
}

// ReadUpload reads the "file" form field with a hard size cap, shared by other modules.
func ReadUpload(c *gin.Context, maxBytes int64) (name string, data []byte, err error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+64*1024)
	fh, err := c.FormFile("file")
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return "", nil, ErrTooLarge
		}
		return "", nil, httpx.NewError(http.StatusBadRequest, "file_missing", "Attach a file in the 'file' field.", "'file' फ़ील्ड में फ़ाइल जोड़ें।")
	}
	if fh.Size > maxBytes {
		return "", nil, ErrTooLarge
	}
	f, err := fh.Open()
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	data, err = io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return "", nil, err
	}
	if int64(len(data)) > maxBytes {
		return "", nil, ErrTooLarge
	}
	return fh.Filename, data, nil
}

func (h *Handler) upload(c *gin.Context) {
	name, data, err := ReadUpload(c, h.Svc.MaxBytes)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := h.Svc.Upload(c.Request.Context(), httpx.UserID(c), name, data)
	if err != nil {
		if errors.Is(err, ErrInfected) {
			h.Audit.Record(c, "document.malware_rejected", "upload", "", nil)
		}
		httpx.Fail(c, err)
		return
	}
	status := http.StatusCreated
	if res.Duplicate {
		status = http.StatusOK
	} else {
		h.Audit.Record(c, "document.upload", "document", res.Document.ID, map[string]any{"type": res.Document.MimeType, "size": res.Document.SizeBytes, "scan": res.Scan.Status})
	}
	httpx.OK(c, status, res)
}

func (h *Handler) list(c *gin.Context) {
	limit, offset := httpx.Page(c)
	q := h.Svc.DB.Where("user_id = ?", httpx.UserID(c))
	if cat := c.Query("category"); cat != "" {
		q = q.Where("category = ?", cat)
	}
	var docs []models.Document
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&docs).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, docs)
}

func (h *Handler) get(c *gin.Context) {
	d, err := h.Svc.Get(httpx.UserID(c), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"document": d, "metadata": decodeMeta(d.Metadata)})
}

func (h *Handler) download(c *gin.Context) {
	d, err := h.Svc.Get(httpx.UserID(c), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	data, err := h.Svc.Content(d)
	if err != nil {
		httpx.Fail(c, fmt.Errorf("decrypt document %s: %w", d.ID, err))
		return
	}
	h.Audit.Record(c, "document.download", "document", d.ID, nil)
	// attachment + nosniff: the browser saves the file instead of rendering it in our origin.
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(d.OriginalName))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, d.MimeType, data)
}

func (h *Handler) text(c *gin.Context) {
	d, err := h.Svc.Get(httpx.UserID(c), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	text, err := h.Svc.OCRText(d)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var findings []pii.Finding
	if c.Query("masked") != "false" { // masked by default; the owner can ask for raw text
		text, findings = pii.Redact(text)
	}
	httpx.OK(c, http.StatusOK, gin.H{"ocrStatus": d.OCRStatus, "text": text, "maskedItems": findings})
}

func (h *Handler) integrity(c *gin.Context) {
	d, err := h.Svc.Get(httpx.UserID(c), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, h.Svc.CheckStoredIntegrity(d))
}

func (h *Handler) compare(c *gin.Context) {
	d, err := h.Svc.Get(httpx.UserID(c), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	_, data, err := ReadUpload(c, h.Svc.MaxBytes)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, h.Svc.CompareWithFile(d, data))
}

// hashOnly computes SHA-256 of a file without storing it.
func (h *Handler) hashOnly(c *gin.Context) {
	name, data, err := ReadUpload(c, h.Svc.MaxBytes)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	sum := sha256.Sum256(data)
	httpx.OK(c, http.StatusOK, gin.H{"fileName": cleanName(name), "sizeBytes": len(data), "sha256": hex.EncodeToString(sum[:]), "stored": false})
}

type updateReq struct {
	Category  *string `json:"category" binding:"omitempty,max=40"`
	ExpiresOn *string `json:"expiresOn" binding:"omitempty,datetime=2006-01-02"`
}

// update changes the category or expiry date. Setting an expiry creates reminders 30, 7 and 1 days before.
func (h *Handler) update(c *gin.Context) {
	d, err := h.Svc.Get(httpx.UserID(c), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var req updateReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	updates := map[string]any{}
	if req.Category != nil && !reCategory.MatchString(strings.ToLower(*req.Category)) {
		httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "validation_failed", "Category may only use letters and underscores.", "श्रेणी में केवल अक्षर और _ हो सकते हैं।"))
		return
	}
	if req.Category != nil {
		updates["category"] = strings.ToLower(*req.Category)
	}
	var exp time.Time
	if req.ExpiresOn != nil {
		exp, _ = time.Parse("2006-01-02", *req.ExpiresOn)
		updates["expires_on"] = exp
	}
	if len(updates) > 0 {
		if err := h.Svc.DB.Model(d).Updates(updates).Error; err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	if req.ExpiresOn != nil {
		h.Svc.DB.Where("document_id = ? AND sent_at IS NULL", d.ID).Delete(&models.Reminder{})
		for _, days := range []int{30, 7, 1} {
			due := exp.AddDate(0, 0, -days)
			if due.Before(time.Now()) {
				continue
			}
			docID := d.ID
			h.Svc.DB.Create(&models.Reminder{ID: models.NewID(), UserID: d.UserID, DocumentID: &docID,
				Title: fmt.Sprintf("%s expires in %d day(s)", d.OriginalName, days), DueAt: due, CreatedAt: time.Now().UTC()})
		}
	}
	h.get(c)
}

func (h *Handler) remove(c *gin.Context) {
	d, err := h.Svc.Get(httpx.UserID(c), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.Svc.Delete(d); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.Audit.Record(c, "document.delete", "document", d.ID, nil)
	c.Status(http.StatusNoContent)
}

var reCategory = regexp.MustCompile(`^[a-z_]{2,40}$`)

func toPNG(data []byte) ([]byte, error) {
	img, _, err := imaging.Decode(data)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = png.Encode(&buf, img)
	return buf.Bytes(), err
}
