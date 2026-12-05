// Package govlegal serves government certificate information, legal draft generation,
// the notary / stamp-vendor directory and application tracking.
package govlegal

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalease/backend/internal/audit"
	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
	"legalease/backend/internal/modules/cybershield"
)

type Handler struct {
	DB    *gorm.DB
	Audit *audit.Logger
	Allow *cybershield.Allowlist
}

const certDisclaimerEn = "Fees, documents and timelines can change. Confirm on the official portal or at your e-Mitra kiosk before applying."
const certDisclaimerHi = "शुल्क, दस्तावेज़ और समय-सीमा बदल सकती है। आवेदन से पहले आधिकारिक पोर्टल या ई-मित्र केंद्र पर पुष्टि करें।"

func (h *Handler) Register(public, authed, admin *gin.RouterGroup) {
	public.GET("/states", h.states)
	public.GET("/states/:code/districts", h.districts)
	public.GET("/certificates", h.listCertificates)
	public.GET("/certificates/:id", h.getCertificate)
	public.GET("/templates", h.listTemplates)
	public.GET("/templates/:id", h.getTemplate)
	public.GET("/directory", h.listDirectory)
	public.GET("/directory/:id", h.getListing)

	authed.POST("/drafts", h.createDraft)
	authed.GET("/drafts", h.listDrafts)
	authed.GET("/drafts/:id", h.getDraft)
	authed.DELETE("/drafts/:id", h.deleteDraft)

	authed.GET("/applications", h.listApplications)
	authed.POST("/applications", h.createApplication)
	authed.GET("/applications/:id", h.getApplication)
	authed.PATCH("/applications/:id", h.updateApplication)
	authed.DELETE("/applications/:id", h.deleteApplication)
	authed.POST("/applications/:id/reminders", h.addReminder)
	authed.GET("/reminders", h.listReminders)

	admin.POST("/certificates", h.createCertificate)
	admin.POST("/certificates/:id/verify", h.verifyCertificate)
	admin.GET("/directory", h.adminDirectory)
	admin.POST("/directory/:id/verify", h.verifyListing)
}

func (h *Handler) states(c *gin.Context) {
	var s []models.State
	h.DB.Order("name_en").Find(&s)
	httpx.OK(c, http.StatusOK, s)
}

func (h *Handler) districts(c *gin.Context) {
	var d []models.District
	h.DB.Where("state_code = ?", strings.ToUpper(c.Param("code"))).Order("name_en").Find(&d)
	httpx.OK(c, http.StatusOK, d)
}

func (h *Handler) listCertificates(c *gin.Context) {
	var q struct {
		State string `form:"state" binding:"omitempty,len=2,alpha"`
		Q     string `form:"q" binding:"omitempty,max=100"`
	}
	if !httpx.BindQuery(c, &q) {
		return
	}
	tx := h.DB.Model(&models.Certificate{})
	if q.State != "" {
		tx = tx.Where("state_code = ?", strings.ToUpper(q.State))
	}
	if q.Q != "" {
		like := "%" + strings.ToLower(q.Q) + "%"
		tx = tx.Where("(LOWER(name_en) LIKE ? OR name_hi LIKE ? OR slug LIKE ?)", like, like, like)
	}
	var list []models.Certificate
	if err := tx.Order("name_en").Find(&list).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OKWithDisclaimer(c, http.StatusOK, list, certDisclaimerEn, certDisclaimerHi)
}

func (h *Handler) getCertificate(c *gin.Context) {
	var cert models.Certificate
	err := h.DB.Preload("Documents").Preload("Steps", func(db *gorm.DB) *gorm.DB { return db.Order("step_no") }).
		First(&cert, "id = ? OR slug = ?", c.Param("id"), c.Param("id")).Error
	if err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	httpx.OKWithDisclaimer(c, http.StatusOK, cert, certDisclaimerEn, certDisclaimerHi)
}

type certReq struct {
	StateCode          string `json:"stateCode" binding:"required,len=2,alpha"`
	Slug               string `json:"slug" binding:"required,max=80"`
	NameEn             string `json:"nameEn" binding:"required,max=200"`
	NameHi             string `json:"nameHi" binding:"required,max=200"`
	DescriptionEn      string `json:"descriptionEn" binding:"max=5000"`
	DescriptionHi      string `json:"descriptionHi" binding:"max=5000"`
	IssuingAuthorityEn string `json:"issuingAuthorityEn" binding:"max=300"`
	IssuingAuthorityHi string `json:"issuingAuthorityHi" binding:"max=300"`
	FeeEn              string `json:"feeEn" binding:"max=300"`
	FeeHi              string `json:"feeHi" binding:"max=300"`
	ProcessingTimeEn   string `json:"processingTimeEn" binding:"max=300"`
	ProcessingTimeHi   string `json:"processingTimeHi" binding:"max=300"`
	OfficialURL        string `json:"officialUrl" binding:"required,url,max=500"`
	SourceURL          string `json:"sourceUrl" binding:"required,url,max=500"`
	Documents          []struct {
		NameEn    string `json:"nameEn" binding:"required,max=200"`
		NameHi    string `json:"nameHi" binding:"required,max=200"`
		Mandatory bool   `json:"mandatory"`
	} `json:"documents" binding:"dive"`
	Steps []struct {
		TextEn string `json:"textEn" binding:"required,max=1000"`
		TextHi string `json:"textHi" binding:"required,max=1000"`
	} `json:"steps" binding:"dive"`
}

func (h *Handler) createCertificate(c *gin.Context) {
	var req certReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	if !h.Allow.IsOfficial(hostOf(req.OfficialURL)) {
		httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "unofficial_url", "The official link must be on an allow-listed government domain.", "आधिकारिक लिंक सरकारी डोमेन पर होना चाहिए।"))
		return
	}
	now := time.Now().UTC()
	cert := models.Certificate{ID: models.NewID(), StateCode: strings.ToUpper(req.StateCode), Slug: req.Slug, NameEn: req.NameEn, NameHi: req.NameHi,
		DescriptionEn: req.DescriptionEn, DescriptionHi: req.DescriptionHi, IssuingAuthorityEn: req.IssuingAuthorityEn, IssuingAuthorityHi: req.IssuingAuthorityHi,
		FeeEn: req.FeeEn, FeeHi: req.FeeHi, ProcessingTimeEn: req.ProcessingTimeEn, ProcessingTimeHi: req.ProcessingTimeHi,
		OfficialURL: req.OfficialURL, SourceURL: req.SourceURL, VerificationStatus: "unverified", CreatedAt: now, UpdatedAt: now}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&cert).Error; err != nil {
			return err
		}
		for _, d := range req.Documents {
			if err := tx.Create(&models.CertificateDocument{ID: models.NewID(), CertificateID: cert.ID, NameEn: d.NameEn, NameHi: d.NameHi, Mandatory: d.Mandatory}).Error; err != nil {
				return err
			}
		}
		for i, s := range req.Steps {
			if err := tx.Create(&models.CertificateStep{ID: models.NewID(), CertificateID: cert.ID, StepNo: i + 1, TextEn: s.TextEn, TextHi: s.TextHi}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusConflict, "conflict", "A certificate with this slug already exists for that state.", "इस राज्य में यह slug पहले से है।"))
		return
	}
	h.Audit.Record(c, "certificate.create", "certificate", cert.ID, nil)
	httpx.OK(c, http.StatusCreated, cert)
}

func (h *Handler) verifyCertificate(c *gin.Context) {
	uid := httpx.UserID(c)
	res := h.DB.Model(&models.Certificate{}).Where("id = ?", c.Param("id")).
		Updates(map[string]any{"verification_status": "verified", "last_verified_on": time.Now().UTC(), "verified_by": uid})
	if res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	h.Audit.Record(c, "certificate.verify", "certificate", c.Param("id"), nil)
	c.Status(http.StatusNoContent)
}

func hostOf(u string) string {
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	}
	if i := strings.IndexAny(u, "/:?#"); i >= 0 {
		u = u[:i]
	}
	return u
}
