package doctrace

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
)

type Handler struct {
	Mon *Monitor
}

// Register mounts user routes (authed) and admin routes (admin only).
func (h *Handler) Register(authed, admin *gin.RouterGroup) {
	g := authed.Group("/doctrace")
	g.GET("/sources", h.listSources) // transparency: users see exactly what is searched
	g.POST("/monitors", h.createMonitor)
	g.GET("/monitors", h.listMonitors)
	g.DELETE("/monitors/:id", h.deleteMonitor)
	g.POST("/monitors/:id/run", h.runNow)
	g.GET("/monitors/:id/runs", h.listRuns)
	g.GET("/runs/:id", h.getRun)
	g.POST("/reports", h.createReport)
	g.GET("/reports", h.listReports)

	a := admin.Group("/doctrace")
	a.POST("/sources", h.createSource)
	a.PATCH("/sources/:id", h.updateSource)
	a.POST("/sources/:id/sync", h.syncSource)
	a.GET("/reports", h.adminReports)
	a.PATCH("/reports/:id", h.adminUpdateReport)
}

func (h *Handler) db() *gorm.DB { return h.Mon.DB }

func (h *Handler) listSources(c *gin.Context) {
	var s []models.DocTraceSource
	h.db().Order("name").Find(&s)
	type sourceView struct {
		models.DocTraceSource
		ItemsIndexed int64 `json:"itemsIndexed"`
	}
	out := make([]sourceView, 0, len(s))
	for _, src := range s {
		var n int64
		h.db().Model(&models.DocTraceItem{}).Where("source_id = ?", src.ID).Count(&n)
		out = append(out, sourceView{src, n})
	}
	httpx.OK(c, http.StatusOK, gin.H{"sources": out, "coverage": Coverage})
}

type monitorReq struct {
	DocumentID string `json:"documentId" binding:"required,uuid"`
	Label      string `json:"label" binding:"max=80"`
}

func (h *Handler) createMonitor(c *gin.Context) {
	var req monitorReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	uid := httpx.UserID(c)
	var doc models.Document
	// Users may monitor only their OWN documents (prevents using DocTrace to track other people).
	if err := h.db().Where("id = ? AND user_id = ?", req.DocumentID, uid).First(&doc).Error; err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	mon := models.DocTraceMonitor{ID: models.NewID(), UserID: uid, DocumentID: doc.ID, Label: req.Label, IsActive: true, CreatedAt: time.Now().UTC()}
	if err := h.db().Create(&mon).Error; err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusConflict, "already_monitored", "This document is already monitored.", "इस दस्तावेज़ की निगरानी पहले से हो रही है।"))
		return
	}
	h.Mon.Audit.Record(c, "doctrace.monitor_create", "doctrace_monitor", mon.ID, nil)
	httpx.OK(c, http.StatusCreated, mon)
}

func (h *Handler) listMonitors(c *gin.Context) {
	var mons []models.DocTraceMonitor
	h.db().Where("user_id = ?", httpx.UserID(c)).Order("created_at DESC").Find(&mons)
	httpx.OK(c, http.StatusOK, mons)
}

func (h *Handler) ownMonitor(c *gin.Context) (*models.DocTraceMonitor, bool) {
	var mon models.DocTraceMonitor
	if err := h.db().Where("id = ? AND user_id = ?", c.Param("id"), httpx.UserID(c)).First(&mon).Error; err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return nil, false
	}
	return &mon, true
}

func (h *Handler) deleteMonitor(c *gin.Context) {
	mon, ok := h.ownMonitor(c)
	if !ok {
		return
	}
	h.db().Delete(mon)
	c.Status(http.StatusNoContent)
}

func (h *Handler) runNow(c *gin.Context) {
	mon, ok := h.ownMonitor(c)
	if !ok {
		return
	}
	run, _, err := h.Mon.Run(c.Request.Context(), mon)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.writeRun(c, run)
}

func (h *Handler) listRuns(c *gin.Context) {
	mon, ok := h.ownMonitor(c)
	if !ok {
		return
	}
	var runs []models.DocTraceRun
	h.db().Where("monitor_id = ?", mon.ID).Order("started_at DESC").Limit(50).Find(&runs)
	httpx.OK(c, http.StatusOK, runs)
}

func (h *Handler) getRun(c *gin.Context) {
	var run models.DocTraceRun
	err := h.db().Joins("JOIN doctrace_monitors m ON m.id = doctrace_runs.monitor_id").
		Where("doctrace_runs.id = ? AND m.user_id = ?", c.Param("id"), httpx.UserID(c)).First(&run).Error
	if err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	h.writeRun(c, &run)
}

type matchView struct {
	models.DocTraceMatch
	Source      string `json:"source"`
	ExternalRef string `json:"externalRef"`
	Title       string `json:"title"`
	Excerpt     string `json:"excerptMasked"`
}

func (h *Handler) writeRun(c *gin.Context, run *models.DocTraceRun) {
	var matches []matchView
	h.db().Table("doctrace_matches AS dm").
		Select("dm.*, s.name AS source, i.external_ref, i.title, i.text_excerpt AS excerpt").
		Joins("JOIN doctrace_items i ON i.id = dm.item_id").
		Joins("JOIN doctrace_sources s ON s.id = i.source_id").
		Where("dm.monitor_id = ?", run.MonitorID).Order("dm.score DESC").Scan(&matches)
	var searched []SourceSearched
	_ = json.Unmarshal([]byte(run.SourcesSearched), &searched)
	httpx.OK(c, http.StatusOK, gin.H{"run": run, "sourcesSearched": searched, "matchesForThisDocument": matches, "coverage": Coverage})
}

type reportReq struct {
	MatchID     *string `json:"matchId" binding:"omitempty,uuid"`
	DocumentID  *string `json:"documentId" binding:"omitempty,uuid"`
	Description string  `json:"description" binding:"required,min=10,max=2000"`
}

// createReport stores a misuse report and returns official places to complain.
func (h *Handler) createReport(c *gin.Context) {
	var req reportReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	uid := httpx.UserID(c)
	if req.DocumentID != nil {
		var n int64
		h.db().Model(&models.Document{}).Where("id = ? AND user_id = ?", *req.DocumentID, uid).Count(&n)
		if n == 0 {
			httpx.Fail(c, httpx.ErrNotFound)
			return
		}
	}
	if req.MatchID != nil {
		var n int64
		h.db().Table("doctrace_matches dm").Joins("JOIN doctrace_monitors m ON m.id = dm.monitor_id").
			Where("dm.id = ? AND m.user_id = ?", *req.MatchID, uid).Count(&n)
		if n == 0 {
			httpx.Fail(c, httpx.ErrNotFound)
			return
		}
	}
	rep := models.MisuseReport{ID: models.NewID(), UserID: uid, MatchID: req.MatchID, DocumentID: req.DocumentID,
		Description: req.Description, Status: "open", CreatedAt: time.Now().UTC()}
	if err := h.db().Create(&rep).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	h.Mon.Audit.Record(c, "doctrace.report_create", "misuse_report", rep.ID, nil)
	httpx.OK(c, http.StatusCreated, gin.H{"report": rep, "nextSteps": []gin.H{
		{"en": "Report cyber crime at https://cybercrime.gov.in or call 1930.", "hi": "साइबर अपराध की शिकायत https://cybercrime.gov.in पर करें या 1930 पर कॉल करें।"},
		{"en": "If your Aadhaar is misused, lock your biometrics at https://myaadhaar.uidai.gov.in.", "hi": "आधार के दुरुपयोग पर https://myaadhaar.uidai.gov.in पर बायोमेट्रिक लॉक करें।"},
		{"en": "LegalEase does not file complaints for you; keep this report as your record.", "hi": "LegalEase आपकी ओर से शिकायत दर्ज नहीं करता; इस रिपोर्ट को अपने रिकॉर्ड के लिए रखें।"},
	}})
}

func (h *Handler) listReports(c *gin.Context) {
	var reps []models.MisuseReport
	h.db().Where("user_id = ?", httpx.UserID(c)).Order("created_at DESC").Find(&reps)
	httpx.OK(c, http.StatusOK, reps)
}

// ───────────── admin ─────────────

type sourceReq struct {
	Name      string `json:"name" binding:"required,min=2,max=120"`
	Kind      string `json:"kind" binding:"required,oneof=local_folder rss"`
	Location  string `json:"location" binding:"required,max=500"`
	TermsNote string `json:"termsNote" binding:"required,min=10,max=1000"` // why we are allowed to use it
}

func (h *Handler) createSource(c *gin.Context) {
	var req sourceReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	if req.Kind == "local_folder" {
		abs, err := filepath.Abs(req.Location)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
			httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "bad_location", "That folder does not exist on the server.", "वह फ़ोल्डर सर्वर पर नहीं है।"))
			return
		}
		req.Location = abs
	}
	src := models.DocTraceSource{ID: models.NewID(), Name: req.Name, Kind: req.Kind, Location: req.Location, TermsNote: req.TermsNote, Enabled: true, CreatedAt: time.Now().UTC()}
	if err := h.db().Create(&src).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	h.Mon.Audit.Record(c, "doctrace.source_create", "doctrace_source", src.ID, map[string]any{"kind": src.Kind})
	httpx.OK(c, http.StatusCreated, src)
}

func (h *Handler) updateSource(c *gin.Context) {
	var req struct {
		Enabled *bool `json:"enabled" binding:"required"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	res := h.db().Model(&models.DocTraceSource{}).Where("id = ?", c.Param("id")).Update("enabled", *req.Enabled)
	if res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	h.Mon.Audit.Record(c, "doctrace.source_update", "doctrace_source", c.Param("id"), map[string]any{"enabled": *req.Enabled})
	c.Status(http.StatusNoContent)
}

func (h *Handler) syncSource(c *gin.Context) {
	var src models.DocTraceSource
	if err := h.db().First(&src, "id = ?", c.Param("id")).Error; err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	n, err := h.Mon.Index.Sync(c.Request.Context(), &src)
	if err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadGateway, "sync_failed", err.Error(), "स्रोत सिंक नहीं हो सका: "+err.Error()))
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"itemsIndexed": n})
}

func (h *Handler) adminReports(c *gin.Context) {
	limit, offset := httpx.Page(c)
	var reps []models.MisuseReport
	h.db().Order("created_at DESC").Limit(limit).Offset(offset).Find(&reps)
	httpx.OK(c, http.StatusOK, reps)
}

func (h *Handler) adminUpdateReport(c *gin.Context) {
	var req struct {
		Status string `json:"status" binding:"required,oneof=open reviewing closed"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	res := h.db().Model(&models.MisuseReport{}).Where("id = ?", c.Param("id")).Update("status", req.Status)
	if errors.Is(res.Error, gorm.ErrRecordNotFound) || res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	h.Mon.Audit.Record(c, "doctrace.report_status", "misuse_report", c.Param("id"), map[string]any{"status": req.Status})
	c.Status(http.StatusNoContent)
}
