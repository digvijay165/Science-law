package cybershield

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalease/backend/internal/ai"
	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
	"legalease/backend/internal/platform/imaging"
	"legalease/backend/internal/platform/ocr"
	"legalease/backend/internal/platform/pii"
	"legalease/backend/internal/platform/scanner"
)

type Handler struct {
	DB       *gorm.DB
	URLs     *URLAnalyzer
	Scanner  scanner.Scanner
	OCR      ocr.Engine
	AI       *ai.Service
	MaxBytes int64
}

const disclaimerEn = "Automated checks can miss new scams and can flag safe content. When in doubt, contact the organisation through its official website or call 1930 (cyber fraud helpline)."
const disclaimerHi = "स्वचालित जांच नई ठगी पकड़ने से चूक सकती है और सुरक्षित चीज़ को भी संदिग्ध बता सकती है। शक होने पर संस्था की आधिकारिक वेबसाइट से संपर्क करें या 1930 (साइबर ठगी हेल्पलाइन) पर कॉल करें।"

// Register mounts CyberShield on the public group (guests allowed, rate-limited by the caller).
func (h *Handler) Register(public *gin.RouterGroup) {
	g := public.Group("/cyber")
	g.POST("/message", h.message)
	g.POST("/url", h.url)
	g.POST("/qr", h.qr)
	g.POST("/document", h.document)
	g.POST("/redact/text", h.redactText)
	g.POST("/redact/image", h.redactImage)
	g.GET("/domain", h.domain)
}

type messageReq struct {
	Text  string `json:"text" binding:"required,min=3,max=5000"`
	UseAI bool   `json:"useAi"`
	// ConsentExternal must be true to use an AI provider that runs outside this computer.
	ConsentExternal bool `json:"consentExternal"`
}

func (h *Handler) message(c *gin.Context) {
	var req messageReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	res := h.URLs.AnalyzeMessage(c.Request.Context(), req.Text)
	if req.UseAI && h.AI.Available() && h.AI.Status().Text.NeedsConsent && !req.ConsentExternal {
		res.AI = &AIOpinion{Skipped: "external_consent_required"}
	} else if req.UseAI && h.AI.Available() {
		out, masked, err := h.AI.Generate(c.Request.Context(), ai.TextRequest{
			System:      "Explain in 2-3 short sentences whether this message looks like a scam and what the reader should do. Answer in the same language as the message.",
			Prompt:      req.Text,
			Temperature: 0.2, MaxTokens: 200,
		})
		if err == nil {
			kinds := make([]string, len(masked))
			for i, k := range masked {
				kinds[i] = string(k)
			}
			res.AI = &AIOpinion{Summary: out.Text, Provider: out.Provider, Masked: kinds}
		} else {
			res.AI = &AIOpinion{Summary: "AI opinion unavailable: " + err.Error()}
		}
	}
	masked, _ := pii.Redact(req.Text)
	h.record(c, "message", masked, res.Verdict, res.Score, res.Reasons)
	httpx.OKWithDisclaimer(c, http.StatusOK, res, disclaimerEn, disclaimerHi)
}

type urlReq struct {
	URL string `json:"url" binding:"required,min=3,max=2048"`
}

func (h *Handler) url(c *gin.Context) {
	var req urlReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	res := h.URLs.Analyze(c.Request.Context(), req.URL)
	h.record(c, "url", res.Host, res.Verdict, res.Score, res.Reasons)
	httpx.OKWithDisclaimer(c, http.StatusOK, res, disclaimerEn, disclaimerHi)
}

// qr accepts either an image upload ("file") or JSON {"payload": "..."} from a phone scanner.
func (h *Handler) qr(c *gin.Context) {
	var payload string
	if strings.HasPrefix(c.ContentType(), "multipart/") {
		data, err := h.readFile(c)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		img, _, err := imaging.Decode(data)
		if err != nil {
			httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "bad_image", "The image could not be read.", "छवि पढ़ी नहीं जा सकी।"))
			return
		}
		payload, err = DecodeQR(img)
		if err != nil {
			httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "no_qr", "No QR code was found. Try a sharper, closer photo.", "कोई QR कोड नहीं मिला। साफ़ और पास से फ़ोटो लें।"))
			return
		}
	} else {
		var req struct {
			Payload string `json:"payload" binding:"required,max=4096"`
		}
		if !httpx.BindJSON(c, &req) {
			return
		}
		payload = req.Payload
	}
	res := h.URLs.AnalyzeQRPayload(c.Request.Context(), payload)
	masked, _ := pii.Redact(payload)
	h.record(c, "qr", masked, res.Verdict, res.Score, res.Reasons)
	httpx.OKWithDisclaimer(c, http.StatusOK, res, disclaimerEn, disclaimerHi)
}

// document scans a file for malware and signs of editing WITHOUT storing it.
func (h *Handler) document(c *gin.Context) {
	data, err := h.readFile(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	scan := h.Scanner.Scan(c.Request.Context(), data)
	out := gin.H{"malwareScan": scan}
	var verdict string
	var score int
	var reasons []Reason
	switch {
	case len(data) >= 5 && string(data[:5]) == "%PDF-":
		r := AnalyzePDF(data)
		out["analysis"], verdict, score, reasons = r, r.Verdict, r.Score, r.Reasons
	default:
		r, err := AnalyzeImage(data)
		if err != nil {
			httpx.Fail(c, httpx.NewError(http.StatusUnsupportedMediaType, "unsupported_type", "Upload a PDF, JPEG, PNG or WebP file.", "PDF, JPEG, PNG या WebP फ़ाइल अपलोड करें।"))
			return
		}
		out["analysis"], verdict, score, reasons = r, r.Verdict, r.Score, r.Reasons
	}
	if scan.Status == scanner.StatusInfected {
		verdict, score = "dangerous", 100
	}
	h.record(c, "document", "[file]", verdict, score, reasons)
	httpx.OKWithDisclaimer(c, http.StatusOK, out, docNote.En, docNote.Hi)
}

func (h *Handler) redactText(c *gin.Context) {
	var req struct {
		Text string `json:"text" binding:"required,max=20000"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	red, findings := pii.Redact(req.Text)
	kinds := map[pii.Kind]int{}
	for _, f := range findings {
		kinds[f.Kind]++
	}
	httpx.OK(c, http.StatusOK, gin.H{"redacted": red, "found": kinds, "items": findings})
}

// redactImage OCRs the image, blacks out detected identifiers and returns a PNG.
// Needs Tesseract; without it the endpoint answers 503 instead of returning an unredacted image.
func (h *Handler) redactImage(c *gin.Context) {
	if !h.OCR.Available() {
		httpx.Fail(c, httpx.NewError(http.StatusServiceUnavailable, "ocr_unavailable", "Image redaction needs Tesseract OCR, which is not installed on this server.", "छवि छिपाने के लिए Tesseract OCR चाहिए, जो इस सर्वर पर नहीं है।"))
		return
	}
	data, err := h.readFile(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	img, format, err := imaging.Decode(data)
	if err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "bad_image", "The image could not be read.", "छवि पढ़ी नहीं जा सकी।"))
		return
	}
	src := data
	if format == "webp" || format == "gif" {
		if src, err = encodePNG(img); err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	words, err := h.OCR.Words(c.Request.Context(), src)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	boxes := pii.FindBoxes(words)
	out, err := pii.BlackOut(img, boxes)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	kinds := make([]string, 0, len(boxes))
	for _, b := range boxes {
		kinds = append(kinds, string(b.Kind))
	}
	h.record(c, "redaction", "[image]", "unknown", 0, nil)
	c.Header("X-Redacted-Count", fmt.Sprint(len(boxes)))
	c.Header("X-Redacted-Kinds", strings.Join(kinds, ","))
	c.Header("Content-Disposition", `attachment; filename="redacted.png"`)
	c.Data(http.StatusOK, "image/png", out)
}

func (h *Handler) domain(c *gin.Context) {
	host := strings.TrimSpace(c.Query("host"))
	if host == "" || len(host) > 253 {
		httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "validation_failed", "Pass ?host=example.gov.in", "?host=example.gov.in भेजें"))
		return
	}
	res := h.URLs.Analyze(c.Request.Context(), host)
	httpx.OK(c, http.StatusOK, gin.H{"host": res.Host, "official": res.Official, "lookalikeOf": res.LookalikeOf, "verdict": res.Verdict})
}

func (h *Handler) readFile(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.MaxBytes+64*1024)
	fh, err := c.FormFile("file")
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return nil, httpx.NewError(http.StatusRequestEntityTooLarge, "file_too_large", "The file is too large.", "फ़ाइल बहुत बड़ी है।")
		}
		return nil, httpx.NewError(http.StatusBadRequest, "file_missing", "Attach a file in the 'file' field.", "'file' फ़ील्ड में फ़ाइल जोड़ें।")
	}
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, h.MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > h.MaxBytes {
		return nil, httpx.NewError(http.StatusRequestEntityTooLarge, "file_too_large", "The file is too large.", "फ़ाइल बहुत बड़ी है।")
	}
	return data, nil
}

// record stores a privacy-safe summary of each check (masked input only).
func (h *Handler) record(c *gin.Context, kind, maskedInput, verdict string, score int, reasons []Reason) {
	if len(maskedInput) > 500 {
		maskedInput = maskedInput[:500]
	}
	codes := make([]string, 0, len(reasons))
	for _, r := range reasons {
		codes = append(codes, r.Code)
	}
	rj, _ := json.Marshal(codes)
	var uid *string
	if id := httpx.UserID(c); id != "" {
		uid = &id
	}
	h.DB.Create(&models.CyberCheck{ID: models.NewID(), UserID: uid, Kind: kind, InputMasked: maskedInput,
		Verdict: verdict, Score: score, Reasons: string(rj), CreatedAt: time.Now().UTC()})
}
