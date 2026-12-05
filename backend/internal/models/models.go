// Package models maps the tables in internal/db/migrations to Go structs for GORM.
// Keep these in step with the SQL; the SQL is authoritative.
package models

import (
	"time"

	"github.com/google/uuid"
)

// NewID returns a random UUIDv4 string, used as the primary key everywhere.
func NewID() string { return uuid.NewString() }

const (
	RoleUser   = "user"
	RoleAdmin  = "admin"
	RoleNotary = "notary"
	RoleVendor = "vendor"
)

type User struct {
	ID            string     `gorm:"primaryKey" json:"id"`
	Email         string     `json:"email"`
	Phone         string     `json:"phone,omitempty"`
	FullName      string     `json:"fullName"`
	PasswordHash  string     `json:"-"`
	Role          string     `json:"role"`
	PreferredLang string     `json:"preferredLang"`
	StateCode     string     `json:"stateCode"`
	IsActive      bool       `json:"isActive"`
	FailedLogins  int        `json:"-"`
	LockedUntil   *time.Time `json:"-"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type RefreshToken struct {
	ID        string `gorm:"primaryKey"`
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	IP        string
	UserAgent string
	CreatedAt time.Time
}

type State struct {
	Code     string `gorm:"primaryKey" json:"code"`
	NameEn   string `json:"nameEn"`
	NameHi   string `json:"nameHi"`
	IsActive bool   `json:"isActive"`
}

type District struct {
	ID        string `gorm:"primaryKey" json:"id"`
	StateCode string `json:"stateCode"`
	NameEn    string `json:"nameEn"`
	NameHi    string `json:"nameHi"`
}

type Certificate struct {
	ID                 string                `gorm:"primaryKey" json:"id"`
	StateCode          string                `json:"stateCode"`
	Slug               string                `json:"slug"`
	NameEn             string                `json:"nameEn"`
	NameHi             string                `json:"nameHi"`
	DescriptionEn      string                `json:"descriptionEn"`
	DescriptionHi      string                `json:"descriptionHi"`
	IssuingAuthorityEn string                `json:"issuingAuthorityEn"`
	IssuingAuthorityHi string                `json:"issuingAuthorityHi"`
	FeeEn              string                `json:"feeEn"`
	FeeHi              string                `json:"feeHi"`
	ProcessingTimeEn   string                `json:"processingTimeEn"`
	ProcessingTimeHi   string                `json:"processingTimeHi"`
	OfficialURL        string                `gorm:"column:official_url" json:"officialUrl"`
	SourceURL          string                `gorm:"column:source_url" json:"sourceUrl"`
	VerificationStatus string                `json:"verificationStatus"`
	LastVerifiedOn     *time.Time            `json:"lastVerifiedOn"`
	VerifiedBy         *string               `json:"-"`
	CreatedAt          time.Time             `json:"createdAt"`
	UpdatedAt          time.Time             `json:"updatedAt"`
	Documents          []CertificateDocument `gorm:"foreignKey:CertificateID" json:"documents,omitempty"`
	Steps              []CertificateStep     `gorm:"foreignKey:CertificateID" json:"steps,omitempty"`
}

type CertificateDocument struct {
	ID            string `gorm:"primaryKey" json:"id"`
	CertificateID string `json:"-"`
	NameEn        string `json:"nameEn"`
	NameHi        string `json:"nameHi"`
	Mandatory     bool   `json:"mandatory"`
}

type CertificateStep struct {
	ID            string `gorm:"primaryKey" json:"id"`
	CertificateID string `json:"-"`
	StepNo        int    `json:"stepNo"`
	TextEn        string `json:"textEn"`
	TextHi        string `json:"textHi"`
}

type Scheme struct {
	ID                 string           `gorm:"primaryKey" json:"id"`
	StateCode          *string          `json:"stateCode"`
	Slug               string           `json:"slug"`
	NameEn             string           `json:"nameEn"`
	NameHi             string           `json:"nameHi"`
	DepartmentEn       string           `json:"departmentEn"`
	DepartmentHi       string           `json:"departmentHi"`
	Category           string           `json:"category"`
	BenefitEn          string           `json:"benefitEn"`
	BenefitHi          string           `json:"benefitHi"`
	DescriptionEn      string           `json:"descriptionEn"`
	DescriptionHi      string           `json:"descriptionHi"`
	ProcedureEn        string           `json:"procedureEn"`
	ProcedureHi        string           `json:"procedureHi"`
	EligibilityRules   string           `json:"-"`
	OfficialURL        string           `gorm:"column:official_url" json:"officialUrl"`
	ApplyURL           string           `gorm:"column:apply_url" json:"applyUrl"`
	SourceURL          string           `gorm:"column:source_url" json:"sourceUrl"`
	Deadline           *time.Time       `json:"deadline"`
	VerificationStatus string           `json:"verificationStatus"`
	LastVerifiedOn     *time.Time       `json:"lastVerifiedOn"`
	VerifiedBy         *string          `json:"-"`
	IsActive           bool             `json:"isActive"`
	CreatedAt          time.Time        `json:"createdAt"`
	UpdatedAt          time.Time        `json:"updatedAt"`
	Documents          []SchemeDocument `gorm:"foreignKey:SchemeID" json:"documents,omitempty"`
}

type SchemeDocument struct {
	ID        string `gorm:"primaryKey" json:"id"`
	SchemeID  string `json:"-"`
	NameEn    string `json:"nameEn"`
	NameHi    string `json:"nameHi"`
	Mandatory bool   `json:"mandatory"`
}

type LegalTemplate struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	Slug      string    `json:"slug"`
	Kind      string    `json:"kind"`
	TitleEn   string    `json:"titleEn"`
	TitleHi   string    `json:"titleHi"`
	BodyEn    string    `json:"-"`
	BodyHi    string    `json:"-"`
	Fields    string    `json:"-"`
	Version   int       `json:"version"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Draft struct {
	ID              string    `gorm:"primaryKey" json:"id"`
	UserID          string    `json:"-"`
	TemplateID      string    `json:"templateId"`
	TemplateVersion int       `json:"templateVersion"`
	Lang            string    `json:"lang"`
	Inputs          string    `json:"-"`
	Output          string    `json:"output"`
	CreatedAt       time.Time `json:"createdAt"`
}

type DirectoryListing struct {
	ID                 string     `gorm:"primaryKey" json:"id"`
	OwnerUserID        *string    `json:"-"`
	Kind               string     `json:"kind"`
	Name               string     `json:"name"`
	StateCode          string     `json:"stateCode"`
	DistrictID         *string    `json:"districtId"`
	Address            string     `json:"address"`
	Phone              string     `json:"phone"`
	Email              string     `json:"email"`
	Languages          string     `json:"languages"`
	LicenceNo          string     `json:"licenceNo"`
	LicenceAuthority   string     `json:"licenceAuthority"`
	VerificationStatus string     `json:"verificationStatus"`
	VerifiedOn         *time.Time `json:"verifiedOn"`
	VerifiedBy         *string    `json:"-"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

type Application struct {
	ID          string     `gorm:"primaryKey" json:"id"`
	UserID      string     `json:"-"`
	Title       string     `json:"title"`
	Department  string     `json:"department"`
	PortalURL   string     `gorm:"column:portal_url" json:"portalUrl"`
	ReferenceNo string     `json:"referenceNo"`
	Status      string     `json:"status"`
	SubmittedOn *time.Time `json:"submittedOn"`
	ExpectedBy  *time.Time `json:"expectedBy"`
	Notes       string     `json:"notes"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type Reminder struct {
	ID            string     `gorm:"primaryKey" json:"id"`
	UserID        string     `json:"-"`
	ApplicationID *string    `json:"applicationId"`
	DocumentID    *string    `json:"documentId"`
	Title         string     `json:"title"`
	DueAt         time.Time  `json:"dueAt"`
	SentAt        *time.Time `json:"sentAt"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type Document struct {
	ID           string     `gorm:"primaryKey" json:"id"`
	UserID       string     `json:"-"`
	OriginalName string     `json:"originalName"`
	StorageKey   string     `json:"-"`
	MimeType     string     `json:"mimeType"`
	SizeBytes    int64      `json:"sizeBytes"`
	SHA256       string     `gorm:"column:sha256" json:"sha256"`
	PHash        *string    `gorm:"column:phash" json:"phash,omitempty"`
	SimHash      *string    `gorm:"column:simhash" json:"simhash,omitempty"`
	Category     string     `json:"category"`
	ScanStatus   string     `json:"scanStatus"`
	ScanDetail   string     `json:"scanDetail"`
	OCRStatus    string     `gorm:"column:ocr_status" json:"ocrStatus"`
	OCRTextEnc   []byte     `gorm:"column:ocr_text_enc" json:"-"`
	Metadata     string     `json:"-"`
	ExpiresOn    *time.Time `json:"expiresOn"`
	WrappedKey   []byte     `json:"-"`
	CreatedAt    time.Time  `json:"createdAt"`
}

type CyberCheck struct {
	ID          string    `gorm:"primaryKey" json:"id"`
	UserID      *string   `json:"-"`
	Kind        string    `json:"kind"`
	InputMasked string    `json:"inputMasked"`
	Verdict     string    `json:"verdict"`
	Score       int       `json:"score"`
	Reasons     string    `json:"-"`
	CreatedAt   time.Time `json:"createdAt"`
}

type DocTraceSource struct {
	ID         string     `gorm:"primaryKey" json:"id"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"`
	Location   string     `json:"location"`
	TermsNote  string     `json:"termsNote"`
	Enabled    bool       `json:"enabled"`
	LastSynced *time.Time `json:"lastSynced"`
	CreatedAt  time.Time  `json:"createdAt"`
}

func (DocTraceSource) TableName() string { return "doctrace_sources" }

type DocTraceItem struct {
	ID          string    `gorm:"primaryKey" json:"id"`
	SourceID    string    `json:"sourceId"`
	ExternalRef string    `json:"externalRef"`
	Title       string    `json:"title"`
	SHA256      *string   `gorm:"column:sha256" json:"-"`
	PHash       *string   `gorm:"column:phash" json:"-"`
	SimHash     *string   `gorm:"column:simhash" json:"-"`
	TextExcerpt string    `json:"textExcerpt"`
	FetchedAt   time.Time `json:"fetchedAt"`
}

func (DocTraceItem) TableName() string { return "doctrace_items" }

type DocTraceMonitor struct {
	ID         string    `gorm:"primaryKey" json:"id"`
	UserID     string    `json:"-"`
	DocumentID string    `json:"documentId"`
	Label      string    `json:"label"`
	IsActive   bool      `json:"isActive"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (DocTraceMonitor) TableName() string { return "doctrace_monitors" }

type DocTraceRun struct {
	ID              string     `gorm:"primaryKey" json:"id"`
	MonitorID       string     `json:"monitorId"`
	StartedAt       time.Time  `json:"startedAt"`
	FinishedAt      *time.Time `json:"finishedAt"`
	SourcesSearched string     `json:"-"`
	ItemsChecked    int        `json:"itemsChecked"`
	MatchesFound    int        `json:"matchesFound"`
	Status          string     `json:"status"`
	Error           string     `json:"error"`
}

func (DocTraceRun) TableName() string { return "doctrace_runs" }

type DocTraceMatch struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	RunID     string    `json:"runId"`
	MonitorID string    `json:"monitorId"`
	ItemID    string    `json:"itemId"`
	MatchType string    `json:"matchType"`
	Score     float64   `json:"score"`
	CreatedAt time.Time `json:"createdAt"`
}

func (DocTraceMatch) TableName() string { return "doctrace_matches" }

type MisuseReport struct {
	ID          string    `gorm:"primaryKey" json:"id"`
	UserID      string    `json:"-"`
	MatchID     *string   `json:"matchId"`
	DocumentID  *string   `json:"documentId"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Alert struct {
	ID        string     `gorm:"primaryKey" json:"id"`
	UserID    string     `json:"-"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	RefType   string     `json:"refType"`
	RefID     string     `json:"refId"`
	ReadAt    *time.Time `json:"readAt"`
	CreatedAt time.Time  `json:"createdAt"`
}

type AuditLog struct {
	ID          string    `gorm:"primaryKey" json:"id"`
	ActorUserID *string   `json:"actorUserId"`
	Action      string    `json:"action"`
	TargetType  string    `json:"targetType"`
	TargetID    string    `json:"targetId"`
	IP          string    `json:"ip"`
	UserAgent   string    `json:"userAgent"`
	Meta        string    `json:"meta"`
	CreatedAt   time.Time `json:"createdAt"`
}

// AppSetting is a runtime setting changed by an administrator. Secrets inside Value are encrypted.
type AppSetting struct {
	Key       string    `gorm:"primaryKey" json:"key"`
	Value     string    `json:"-"`
	UpdatedBy *string   `json:"updatedBy"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (AppSetting) TableName() string { return "app_settings" }
