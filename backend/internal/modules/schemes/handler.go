package schemes

import (
	"encoding/json"
	"net/http"
	"sort"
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

const (
	disclaimerEn = "Eligibility shown here is an estimate from recorded rules. Only the issuing department can confirm eligibility. Always check the official website before applying."
	disclaimerHi = "यहाँ दिखाई गई पात्रता दर्ज नियमों पर आधारित अनुमान है। पात्रता की पुष्टि केवल संबंधित विभाग कर सकता है। आवेदन से पहले हमेशा आधिकारिक वेबसाइट देखें।"
	staleAfter   = 180 * 24 * time.Hour
)

func (h *Handler) Register(public, admin *gin.RouterGroup) {
	g := public.Group("/schemes")
	g.GET("", h.search)
	g.GET("/categories", h.categories)
	g.GET("/:id", h.get)
	g.POST("/match", h.match)

	a := admin.Group("/schemes")
	a.POST("", h.create)
	a.PUT("/:id", h.update)
	a.POST("/:id/verify", h.verify)
}

type searchQuery struct {
	State    string `form:"state" binding:"omitempty,len=2,alpha"`
	Category string `form:"category" binding:"omitempty,max=30"`
	Q        string `form:"q" binding:"omitempty,max=100"`
	Verified bool   `form:"verifiedOnly"`
}

// search filters by state (state schemes + central schemes), category, verification and free text.
func (h *Handler) search(c *gin.Context) {
	var q searchQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	limit, offset := httpx.Page(c)
	tx := h.DB.Model(&models.Scheme{}).Where("is_active = ?", true)
	if q.State != "" {
		tx = tx.Where("(state_code = ? OR state_code IS NULL)", strings.ToUpper(q.State))
	}
	if q.Category != "" {
		tx = tx.Where("category = ?", q.Category)
	}
	if q.Verified {
		tx = tx.Where("verification_status = ?", "verified")
	}
	if q.Q != "" {
		like := "%" + escapeLike(strings.ToLower(q.Q)) + "%"
		// Parameterised LIKE: user text is never concatenated into SQL.
		tx = tx.Where("(LOWER(name_en) LIKE ? ESCAPE '\\' OR name_hi LIKE ? ESCAPE '\\' OR LOWER(description_en) LIKE ? ESCAPE '\\' OR LOWER(department_en) LIKE ? ESCAPE '\\')", like, like, like, like)
	}
	var total int64
	tx.Count(&total)
	var list []models.Scheme
	if err := tx.Order("name_en").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OKWithDisclaimer(c, http.StatusOK, gin.H{"items": withFreshness(list), "total": total}, disclaimerEn, disclaimerHi)
}

func (h *Handler) categories(c *gin.Context) {
	var cats []string
	h.DB.Model(&models.Scheme{}).Where("is_active = ?", true).Distinct().Pluck("category", &cats)
	sort.Strings(cats)
	httpx.OK(c, http.StatusOK, cats)
}

func (h *Handler) get(c *gin.Context) {
	var s models.Scheme
	if err := h.DB.Preload("Documents").First(&s, "id = ? OR slug = ?", c.Param("id"), c.Param("id")).Error; err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	rules, _ := ParseRules(s.EligibilityRules)
	httpx.OKWithDisclaimer(c, http.StatusOK, gin.H{"scheme": withFreshness([]models.Scheme{s})[0], "eligibilityRules": rules}, disclaimerEn, disclaimerHi)
}

type matchResult struct {
	Scheme     schemeView `json:"scheme"`
	Evaluation Evaluation `json:"evaluation"`
}

// match evaluates every active scheme for the user's state against the submitted profile.
// The profile is NOT stored.
func (h *Handler) match(c *gin.Context) {
	var p Profile
	if !httpx.BindJSON(c, &p) {
		return
	}
	tx := h.DB.Preload("Documents").Where("is_active = ?", true)
	if p.StateCode != "" {
		tx = tx.Where("(state_code = ? OR state_code IS NULL)", strings.ToUpper(p.StateCode))
	}
	if p.CategoryFilter != "" {
		tx = tx.Where("category = ?", p.CategoryFilter)
	}
	var list []models.Scheme
	if err := tx.Find(&list).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	views := withFreshness(list)
	var out []matchResult
	for i, s := range list {
		r, err := ParseRules(s.EligibilityRules)
		if err != nil {
			continue
		}
		ev := Evaluate(r, p)
		if ev.Status == NotEligible && c.Query("includeIneligible") != "true" {
			continue
		}
		out = append(out, matchResult{Scheme: views[i], Evaluation: ev})
	}
	rank := map[Status]int{PotentiallyEligible: 0, NeedsCheck: 1, NotEligible: 2}
	sort.SliceStable(out, func(i, j int) bool { return rank[out[i].Evaluation.Status] < rank[out[j].Evaluation.Status] })
	httpx.OKWithDisclaimer(c, http.StatusOK, gin.H{"results": out, "count": len(out)}, disclaimerEn, disclaimerHi)
}

type schemeView struct {
	models.Scheme
	Freshness string `json:"freshness"` // verified_recently | needs_reverification | never_verified
}

func withFreshness(list []models.Scheme) []schemeView {
	out := make([]schemeView, len(list))
	for i, s := range list {
		f := "never_verified"
		if s.LastVerifiedOn != nil {
			if time.Since(*s.LastVerifiedOn) > staleAfter {
				f = "needs_reverification"
			} else {
				f = "verified_recently"
			}
		}
		out[i] = schemeView{Scheme: s, Freshness: f}
	}
	return out
}

// ───────────── admin ─────────────

type docReq struct {
	NameEn    string `json:"nameEn" binding:"required,max=200"`
	NameHi    string `json:"nameHi" binding:"required,max=200"`
	Mandatory bool   `json:"mandatory"`
}

type schemeReq struct {
	StateCode     *string         `json:"stateCode" binding:"omitempty,len=2,alpha"`
	Slug          string          `json:"slug" binding:"required,max=80"`
	NameEn        string          `json:"nameEn" binding:"required,max=200"`
	NameHi        string          `json:"nameHi" binding:"required,max=200"`
	DepartmentEn  string          `json:"departmentEn" binding:"max=200"`
	DepartmentHi  string          `json:"departmentHi" binding:"max=200"`
	Category      string          `json:"category" binding:"required,max=30"`
	BenefitEn     string          `json:"benefitEn" binding:"max=2000"`
	BenefitHi     string          `json:"benefitHi" binding:"max=2000"`
	DescriptionEn string          `json:"descriptionEn" binding:"max=5000"`
	DescriptionHi string          `json:"descriptionHi" binding:"max=5000"`
	ProcedureEn   string          `json:"procedureEn" binding:"max=5000"`
	ProcedureHi   string          `json:"procedureHi" binding:"max=5000"`
	Eligibility   json.RawMessage `json:"eligibilityRules"`
	OfficialURL   string          `json:"officialUrl" binding:"required,url,max=500"`
	ApplyURL      string          `json:"applyUrl" binding:"omitempty,url,max=500"`
	SourceURL     string          `json:"sourceUrl" binding:"required,url,max=500"`
	Deadline      *string         `json:"deadline" binding:"omitempty,datetime=2006-01-02"`
	Documents     []docReq        `json:"documents" binding:"dive"`
}

func (h *Handler) fromReq(req schemeReq, s *models.Scheme) *httpx.Error {
	rules := "{}"
	if len(req.Eligibility) > 0 {
		if _, err := ParseRules(string(req.Eligibility)); err != nil {
			e := httpx.NewError(http.StatusUnprocessableEntity, "invalid_rules", err.Error(), "पात्रता नियम गलत हैं।")
			return e
		}
		rules = string(req.Eligibility)
	}
	for _, u := range []string{req.OfficialURL, req.ApplyURL} {
		if u != "" && !h.isOfficialURL(u) {
			return httpx.NewError(http.StatusUnprocessableEntity, "unofficial_url", "Official and apply links must be on a government domain from the allowlist.", "आधिकारिक लिंक सरकारी डोमेन पर होना चाहिए।")
		}
	}
	if req.StateCode != nil {
		up := strings.ToUpper(*req.StateCode)
		s.StateCode = &up
	}
	s.Slug, s.NameEn, s.NameHi, s.DepartmentEn, s.DepartmentHi = req.Slug, req.NameEn, req.NameHi, req.DepartmentEn, req.DepartmentHi
	s.Category, s.BenefitEn, s.BenefitHi, s.DescriptionEn, s.DescriptionHi = req.Category, req.BenefitEn, req.BenefitHi, req.DescriptionEn, req.DescriptionHi
	s.ProcedureEn, s.ProcedureHi, s.EligibilityRules = req.ProcedureEn, req.ProcedureHi, rules
	s.OfficialURL, s.ApplyURL, s.SourceURL = req.OfficialURL, req.ApplyURL, req.SourceURL
	s.Deadline = nil
	if req.Deadline != nil {
		d, _ := time.Parse("2006-01-02", *req.Deadline)
		s.Deadline = &d
	}
	// Any content change resets verification: someone must re-check the official source.
	s.VerificationStatus, s.LastVerifiedOn, s.VerifiedBy = "unverified", nil, nil
	s.UpdatedAt = time.Now().UTC()
	return nil
}

func (h *Handler) isOfficialURL(u string) bool {
	host := u
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	if i := strings.IndexAny(host, "/:?#"); i >= 0 {
		host = host[:i]
	}
	return h.Allow.IsOfficial(host)
}

func (h *Handler) create(c *gin.Context) {
	var req schemeReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	s := models.Scheme{ID: models.NewID(), IsActive: true, CreatedAt: time.Now().UTC()}
	if e := h.fromReq(req, &s); e != nil {
		httpx.Fail(c, e)
		return
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&s).Error; err != nil {
			return err
		}
		return h.saveDocs(tx, s.ID, req.Documents)
	})
	if err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusConflict, "conflict", "A scheme with this slug already exists.", "इस slug वाली योजना पहले से है।"))
		return
	}
	h.Audit.Record(c, "scheme.create", "scheme", s.ID, nil)
	httpx.OK(c, http.StatusCreated, s)
}

func (h *Handler) update(c *gin.Context) {
	var s models.Scheme
	if err := h.DB.First(&s, "id = ?", c.Param("id")).Error; err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	var req schemeReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	if e := h.fromReq(req, &s); e != nil {
		httpx.Fail(c, e)
		return
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&s).Error; err != nil {
			return err
		}
		if err := tx.Where("scheme_id = ?", s.ID).Delete(&models.SchemeDocument{}).Error; err != nil {
			return err
		}
		return h.saveDocs(tx, s.ID, req.Documents)
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.Audit.Record(c, "scheme.update", "scheme", s.ID, nil)
	httpx.OK(c, http.StatusOK, s)
}

func (h *Handler) saveDocs(tx *gorm.DB, schemeID string, docs []docReq) error {
	for _, d := range docs {
		if err := tx.Create(&models.SchemeDocument{ID: models.NewID(), SchemeID: schemeID, NameEn: d.NameEn, NameHi: d.NameHi, Mandatory: d.Mandatory}).Error; err != nil {
			return err
		}
	}
	return nil
}

// verify records that an admin checked the scheme against its official source today.
func (h *Handler) verify(c *gin.Context) {
	now := time.Now().UTC()
	uid := httpx.UserID(c)
	res := h.DB.Model(&models.Scheme{}).Where("id = ?", c.Param("id")).
		Updates(map[string]any{"verification_status": "verified", "last_verified_on": now, "verified_by": uid})
	if res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	h.Audit.Record(c, "scheme.verify", "scheme", c.Param("id"), nil)
	c.Status(http.StatusNoContent)
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
