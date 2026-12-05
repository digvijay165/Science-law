package govlegal

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
)

const dirDisclaimerEn = "'Verified listing' means an admin checked this person's licence details. It does not verify any document or stamp paper they provide. Confirm stamp papers through the official e-stamping or treasury channel."
const dirDisclaimerHi = "'सत्यापित सूची' का मतलब है कि एडमिन ने इस व्यक्ति के लाइसेंस विवरण जांचे हैं। यह उनके दिए किसी दस्तावेज़ या स्टाम्प पेपर को सत्यापित नहीं करता। स्टाम्प पेपर की पुष्टि आधिकारिक ई-स्टाम्पिंग या कोषागार से करें।"

// RegisterPartner mounts the routes notaries and vendors use to manage their own listing.
func (h *Handler) RegisterPartner(partner *gin.RouterGroup) {
	partner.GET("/directory/me", h.myListing)
	partner.PUT("/directory/me", h.upsertMyListing)
}

// listDirectory is public and returns verified listings only.
func (h *Handler) listDirectory(c *gin.Context) { h.directory(c, false) }

// adminDirectory returns every listing, including pending and rejected ones, for review.
func (h *Handler) adminDirectory(c *gin.Context) { h.directory(c, true) }

func (h *Handler) directory(c *gin.Context, all bool) {
	var q struct {
		Kind       string `form:"kind" binding:"omitempty,oneof=notary stamp_vendor"`
		State      string `form:"state" binding:"omitempty,len=2,alpha"`
		DistrictID string `form:"districtId" binding:"omitempty,uuid"`
	}
	if !httpx.BindQuery(c, &q) {
		return
	}
	limit, offset := httpx.Page(c)
	tx := h.DB.Model(&models.DirectoryListing{})
	if !all {
		tx = tx.Where("verification_status = ?", "verified")
	}
	if q.Kind != "" {
		tx = tx.Where("kind = ?", q.Kind)
	}
	if q.State != "" {
		tx = tx.Where("state_code = ?", strings.ToUpper(q.State))
	}
	if q.DistrictID != "" {
		tx = tx.Where("district_id = ?", q.DistrictID)
	}
	var list []models.DirectoryListing
	if err := tx.Order("name").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OKWithDisclaimer(c, http.StatusOK, list, dirDisclaimerEn, dirDisclaimerHi)
}

func (h *Handler) getListing(c *gin.Context) {
	var l models.DirectoryListing
	if err := h.DB.First(&l, "id = ? AND verification_status = ?", c.Param("id"), "verified").Error; err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	httpx.OKWithDisclaimer(c, http.StatusOK, l, dirDisclaimerEn, dirDisclaimerHi)
}

func (h *Handler) myListing(c *gin.Context) {
	var l models.DirectoryListing
	if err := h.DB.First(&l, "owner_user_id = ?", httpx.UserID(c)).Error; err != nil {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	httpx.OK(c, http.StatusOK, l)
}

type listingReq struct {
	Name             string  `json:"name" binding:"required,min=2,max=120"`
	StateCode        string  `json:"stateCode" binding:"required,len=2,alpha"`
	DistrictID       *string `json:"districtId" binding:"omitempty,uuid"`
	Address          string  `json:"address" binding:"required,max=300"`
	Phone            string  `json:"phone" binding:"omitempty,numeric,len=10"`
	Email            string  `json:"email" binding:"omitempty,email,max=254"`
	Languages        string  `json:"languages" binding:"omitempty,max=60"`
	LicenceNo        string  `json:"licenceNo" binding:"required,max=60"`
	LicenceAuthority string  `json:"licenceAuthority" binding:"required,max=200"`
}

// upsertMyListing lets a notary or vendor create or edit their own listing. Any edit puts the
// listing back to "pending" so an admin re-checks the licence details.
func (h *Handler) upsertMyListing(c *gin.Context) {
	var req listingReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	uid := httpx.UserID(c)
	kind := "notary"
	if httpx.Role(c) == models.RoleVendor {
		kind = "stamp_vendor"
	}
	if req.DistrictID != nil {
		var n int64
		h.DB.Model(&models.District{}).Where("id = ? AND state_code = ?", *req.DistrictID, strings.ToUpper(req.StateCode)).Count(&n)
		if n == 0 {
			httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "bad_district", "District does not belong to that state.", "जिला उस राज्य का नहीं है।"))
			return
		}
	}
	now := time.Now().UTC()
	var l models.DirectoryListing
	err := h.DB.First(&l, "owner_user_id = ?", uid).Error
	isNew := errors.Is(err, gorm.ErrRecordNotFound)
	if err != nil && !isNew {
		httpx.Fail(c, err)
		return
	}
	if isNew {
		l = models.DirectoryListing{ID: models.NewID(), OwnerUserID: &uid, CreatedAt: now}
	}
	l.Kind, l.Name, l.StateCode, l.DistrictID, l.Address = kind, req.Name, strings.ToUpper(req.StateCode), req.DistrictID, req.Address
	l.Phone, l.Email, l.Languages, l.LicenceNo, l.LicenceAuthority = req.Phone, req.Email, defaultStr(req.Languages, "hi,en"), req.LicenceNo, req.LicenceAuthority
	l.VerificationStatus, l.VerifiedOn, l.VerifiedBy, l.UpdatedAt = "pending", nil, nil, now
	if err := h.DB.Save(&l).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	h.Audit.Record(c, "directory.upsert", "directory_listing", l.ID, nil)
	httpx.OK(c, http.StatusOK, l)
}

func (h *Handler) verifyListing(c *gin.Context) {
	var req struct {
		Status string `json:"status" binding:"required,oneof=verified rejected pending"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	uid := httpx.UserID(c)
	updates := map[string]any{"verification_status": req.Status, "verified_by": uid, "verified_on": nil}
	if req.Status == "verified" {
		updates["verified_on"] = time.Now().UTC()
	}
	res := h.DB.Model(&models.DirectoryListing{}).Where("id = ?", c.Param("id")).Updates(updates)
	if res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	h.Audit.Record(c, "directory.verify", "directory_listing", c.Param("id"), map[string]any{"status": req.Status})
	c.Status(http.StatusNoContent)
}

func defaultStr(v, d string) string {
	if v == "" {
		return d
	}
	return v
}
