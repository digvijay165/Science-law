package govlegal

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
)

// LegalEase never logs in to government portals on the user's behalf: the user types the
// reference number they received, and we only remind them to check status themselves.

type applicationReq struct {
	Title       string  `json:"title" binding:"required,min=2,max=200"`
	Department  string  `json:"department" binding:"max=200"`
	PortalURL   string  `json:"portalUrl" binding:"omitempty,url,max=500"`
	ReferenceNo string  `json:"referenceNo" binding:"max=80"`
	Status      string  `json:"status" binding:"omitempty,oneof=draft submitted in_review approved rejected closed"`
	SubmittedOn *string `json:"submittedOn" binding:"omitempty,datetime=2006-01-02"`
	ExpectedBy  *string `json:"expectedBy" binding:"omitempty,datetime=2006-01-02"`
	Notes       string  `json:"notes" binding:"max=2000"`
}

func parseDate(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return nil
	}
	return &t
}

func (h *Handler) listApplications(c *gin.Context) {
	var list []models.Application
	tx := h.DB.Where("user_id = ?", httpx.UserID(c))
	if s := c.Query("status"); s != "" {
		tx = tx.Where("status = ?", s)
	}
	tx.Order("updated_at DESC").Limit(200).Find(&list)
	httpx.OK(c, http.StatusOK, list)
}

func (h *Handler) createApplication(c *gin.Context) {
	var req applicationReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	now := time.Now().UTC()
	a := models.Application{ID: models.NewID(), UserID: httpx.UserID(c), Title: req.Title, Department: req.Department, PortalURL: req.PortalURL,
		ReferenceNo: req.ReferenceNo, Status: defaultStr(req.Status, "submitted"), SubmittedOn: parseDate(req.SubmittedOn),
		ExpectedBy: parseDate(req.ExpectedBy), Notes: req.Notes, CreatedAt: now, UpdatedAt: now}
	if err := h.DB.Create(&a).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	if a.ExpectedBy != nil { // automatic reminder on the expected date
		appID := a.ID
		h.DB.Create(&models.Reminder{ID: models.NewID(), UserID: a.UserID, ApplicationID: &appID,
			Title: "Check the status of: " + a.Title, DueAt: *a.ExpectedBy, CreatedAt: now})
	}
	httpx.OK(c, http.StatusCreated, a)
}

func (h *Handler) ownApplication(c *gin.Context) (*models.Application, bool) {
	var a models.Application
	if err := h.DB.Where("id = ? AND user_id = ?", c.Param("id"), httpx.UserID(c)).First(&a).Error; err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return nil, false
	}
	return &a, true
}

func (h *Handler) getApplication(c *gin.Context) {
	a, ok := h.ownApplication(c)
	if !ok {
		return
	}
	var rem []models.Reminder
	h.DB.Where("application_id = ?", a.ID).Order("due_at").Find(&rem)
	httpx.OK(c, http.StatusOK, gin.H{"application": a, "reminders": rem})
}

func (h *Handler) updateApplication(c *gin.Context) {
	a, ok := h.ownApplication(c)
	if !ok {
		return
	}
	var req applicationReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	a.Title, a.Department, a.PortalURL, a.ReferenceNo, a.Notes = req.Title, req.Department, req.PortalURL, req.ReferenceNo, req.Notes
	if req.Status != "" {
		a.Status = req.Status
	}
	a.SubmittedOn, a.ExpectedBy, a.UpdatedAt = parseDate(req.SubmittedOn), parseDate(req.ExpectedBy), time.Now().UTC()
	if err := h.DB.Save(a).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, a)
}

func (h *Handler) deleteApplication(c *gin.Context) {
	a, ok := h.ownApplication(c)
	if !ok {
		return
	}
	h.DB.Delete(a)
	c.Status(http.StatusNoContent)
}

func (h *Handler) addReminder(c *gin.Context) {
	a, ok := h.ownApplication(c)
	if !ok {
		return
	}
	var req struct {
		Title string `json:"title" binding:"required,max=200"`
		DueAt string `json:"dueAt" binding:"required,datetime=2006-01-02T15:04:05Z07:00"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	due, _ := time.Parse(time.RFC3339, req.DueAt)
	appID := a.ID
	r := models.Reminder{ID: models.NewID(), UserID: a.UserID, ApplicationID: &appID, Title: req.Title, DueAt: due.UTC(), CreatedAt: time.Now().UTC()}
	if err := h.DB.Create(&r).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, r)
}

func (h *Handler) listReminders(c *gin.Context) {
	var rem []models.Reminder
	h.DB.Where("user_id = ?", httpx.UserID(c)).Order("due_at").Limit(200).Find(&rem)
	httpx.OK(c, http.StatusOK, rem)
}
