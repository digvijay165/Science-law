package admin

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"legalease/backend/internal/ai"
	"legalease/backend/internal/httpx"
	"legalease/backend/internal/platform/scanner"
)

var errConsent = httpx.NewError(http.StatusPreconditionRequired, "external_consent_required",
	"This AI service runs outside this computer. Please confirm that you agree to send your (masked) text or voice to it.",
	"यह AI सेवा इस कंप्यूटर के बाहर चलती है। कृपया पुष्टि करें कि आप अपना (छिपाया गया) टेक्स्ट या आवाज़ भेजने के लिए सहमत हैं।")

func aiErr(err error) *httpx.Error {
	switch {
	case errors.Is(err, ai.ErrNotConfigured):
		return httpx.NewError(http.StatusServiceUnavailable, "ai_not_configured", "This service is not configured on this server.", "यह सेवा इस सर्वर पर चालू नहीं है।")
	case errors.Is(err, ai.ErrExternalNotAllowed):
		return httpx.NewError(http.StatusServiceUnavailable, "ai_external_blocked", err.Error(), "बाहरी AI सेवा बंद है।")
	default:
		return httpx.NewError(http.StatusBadGateway, "ai_failed", "The service did not answer. Try again later.", "सेवा ने जवाब नहीं दिया। बाद में प्रयास करें।")
	}
}

// transcribe: multipart "file" (audio), "lang" (en|hi), "consentExternal" (true when the user agreed).
func (h *Handler) transcribe(c *gin.Context) {
	st := h.AI.Status().STT
	if !st.Available {
		httpx.Fail(c, aiErr(ai.ErrNotConfigured))
		return
	}
	if st.NeedsConsent && c.PostForm("consentExternal") != "true" {
		httpx.Fail(c, errConsent)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 11<<20)
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "file_missing", "Attach the recording in the 'file' field (max 10 MB).", "रिकॉर्डिंग 'file' फ़ील्ड में भेजें (अधिकतम 10 MB)।"))
		return
	}
	mime := fh.Header.Get("Content-Type")
	if !strings.HasPrefix(mime, "audio/") && !strings.HasPrefix(mime, "video/webm") {
		httpx.Fail(c, httpx.NewError(http.StatusUnsupportedMediaType, "unsupported_type", "Only audio recordings are accepted.", "केवल ऑडियो रिकॉर्डिंग मान्य है।"))
		return
	}
	f, err := fh.Open()
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	defer f.Close()
	audio, _ := io.ReadAll(io.LimitReader(f, 10<<20))
	lang := c.DefaultPostForm("lang", "hi")
	if lang != "hi" && lang != "en" {
		lang = "hi"
	}
	t, err := h.AI.Transcribe(c.Request.Context(), audio, mime, lang)
	if err != nil {
		h.Log.Warn("transcribe failed", "err", err)
		httpx.Fail(c, aiErr(err))
		return
	}
	// The recording is not stored. The transcript is returned only to the caller.
	httpx.OK(c, http.StatusOK, gin.H{"text": t.Text, "language": t.Language, "provider": st.Provider})
}

type speakReq struct {
	Text            string `json:"text" binding:"required,min=1,max=1500"`
	Lang            string `json:"lang" binding:"omitempty,oneof=en hi"`
	ConsentExternal bool   `json:"consentExternal"`
}

func (h *Handler) speak(c *gin.Context) {
	var req speakReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	st := h.AI.Status().TTS
	if !st.Available {
		httpx.Fail(c, aiErr(ai.ErrNotConfigured))
		return
	}
	if st.NeedsConsent && !req.ConsentExternal {
		httpx.Fail(c, errConsent)
		return
	}
	a, err := h.AI.Synthesize(c.Request.Context(), req.Text, orDefault(req.Lang, "hi"))
	if err != nil {
		h.Log.Warn("speak failed", "err", err)
		httpx.Fail(c, aiErr(err))
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, a.MIME, a.Data)
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// ───────────── capabilities (public, no secrets) ─────────────

type clamCache struct {
	mu     sync.Mutex
	at     time.Time
	status string
}

func (h *Handler) clamStatus(c *gin.Context) string {
	h.clam.mu.Lock()
	defer h.clam.mu.Unlock()
	if time.Since(h.clam.at) < 30*time.Second && h.clam.status != "" {
		return h.clam.status
	}
	s := "not_configured"
	if cv, ok := h.Scanner.(*scanner.ClamAV); ok && cv.Addr != "" {
		if err := cv.Ping(c.Request.Context()); err != nil {
			s = "unreachable"
		} else {
			s = "ok"
		}
	} else if h.Scanner != nil {
		if _, ok := h.Scanner.(*scanner.ClamAV); !ok {
			s = "ok" // a non-ClamAV scanner injected (tests)
		}
	}
	h.clam.status, h.clam.at = s, time.Now()
	return s
}

// capabilities tells the frontend which optional features work right now, so it can show
// "unavailable" instead of pretending. It never includes keys, URLs or model endpoints.
func (h *Handler) capabilities(c *gin.Context) {
	httpx.OK(c, http.StatusOK, gin.H{
		"ai":           h.AI.Status(),
		"ocr":          h.OCR.Available(),
		"malwareScan":  h.clamStatus(c),
		"safeBrowsing": h.SafeBrowsing,
		"domainAge":    h.RDAP,
		"maxUploadMB":  h.MaxUploadMB,
		// No official government verification API is connected. The UI must say so.
		"officialVerification": gin.H{"stampPaper": false, "digilocker": false, "applicationStatus": false},
	})
}
