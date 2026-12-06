// Command seed loads starter content (content/rajasthan.json) and creates the first admin.
//
//	ADMIN_EMAIL=admin@example.com ADMIN_PASSWORD='a-long-password-1' go run ./cmd/seed
//
// It is idempotent: existing rows (matched by slug / code) are left unchanged.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"

	"legalease/backend/internal/db"
	"legalease/backend/internal/models"
	"legalease/backend/internal/security"
)

type content struct {
	States    []models.State `json:"states"`
	Districts []struct {
		StateCode, NameEn, NameHi string
	} `json:"districts"`
	Certificates []struct {
		models.Certificate
		Docs  []models.CertificateDocument `json:"docs"`
		Steps []models.CertificateStep     `json:"stepsList"`
	} `json:"certificates"`
	Schemes []struct {
		models.Scheme
		Rules json.RawMessage         `json:"rules"`
		Docs  []models.SchemeDocument `json:"docs"`
	} `json:"schemes"`
	Templates []struct {
		models.LegalTemplate
		BodyEnText string          `json:"bodyEn"`
		BodyHiText string          `json:"bodyHi"`
		FieldList  json.RawMessage `json:"fields"`
	} `json:"templates"`
}

func main() {
	loadEnv(".env")
	path := env("DATABASE_URL", env("DB_PATH", "./data/legalease.db"))
	gdb, err := db.Open(path)
	must(err)
	must(db.Migrate(gdb))

	raw, err := os.ReadFile(env("SEED_FILE", "content/rajasthan.json"))
	must(err)
	var c content
	must(json.Unmarshal(raw, &c))
	now := time.Now().UTC()

	must(gdb.Transaction(func(tx *gorm.DB) error {
		for _, s := range c.States {
			if exists(tx, &models.State{}, "code = ?", s.Code) {
				continue
			}
			if err := tx.Create(&s).Error; err != nil {
				return err
			}
		}
		for _, d := range c.Districts {
			if exists(tx, &models.District{}, "state_code = ? AND name_en = ?", d.StateCode, d.NameEn) {
				continue
			}
			if err := tx.Create(&models.District{ID: models.NewID(), StateCode: d.StateCode, NameEn: d.NameEn, NameHi: d.NameHi}).Error; err != nil {
				return err
			}
		}
		for _, ce := range c.Certificates {
			cert := ce.Certificate
			if exists(tx, &models.Certificate{}, "state_code = ? AND slug = ?", cert.StateCode, cert.Slug) {
				continue
			}
			cert.ID, cert.CreatedAt, cert.UpdatedAt = models.NewID(), now, now
			cert.VerificationStatus, cert.Documents, cert.Steps = "unverified", nil, nil
			if err := tx.Create(&cert).Error; err != nil {
				return err
			}
			for _, d := range ce.Docs {
				d.ID, d.CertificateID = models.NewID(), cert.ID
				if err := tx.Create(&d).Error; err != nil {
					return err
				}
			}
			for i, s := range ce.Steps {
				s.ID, s.CertificateID, s.StepNo = models.NewID(), cert.ID, i+1
				if err := tx.Create(&s).Error; err != nil {
					return err
				}
			}
		}
		for _, se := range c.Schemes {
			s := se.Scheme
			if exists(tx, &models.Scheme{}, "slug = ?", s.Slug) {
				continue
			}
			s.ID, s.CreatedAt, s.UpdatedAt, s.IsActive = models.NewID(), now, now, true
			s.VerificationStatus, s.Documents = "unverified", nil
			s.EligibilityRules = "{}"
			if len(se.Rules) > 0 {
				s.EligibilityRules = string(se.Rules)
			}
			if err := tx.Create(&s).Error; err != nil {
				return err
			}
			for _, d := range se.Docs {
				d.ID, d.SchemeID = models.NewID(), s.ID
				if err := tx.Create(&d).Error; err != nil {
					return err
				}
			}
		}
		for _, te := range c.Templates {
			t := te.LegalTemplate
			if exists(tx, &models.LegalTemplate{}, "slug = ?", t.Slug) {
				continue
			}
			t.ID, t.CreatedAt, t.UpdatedAt, t.IsActive, t.Version = models.NewID(), now, now, true, 1
			t.BodyEn, t.BodyHi, t.Fields = te.BodyEnText, te.BodyHiText, string(te.FieldList)
			if err := tx.Create(&t).Error; err != nil {
				return err
			}
		}
		return nil
	}))
	fmt.Println("content seeded (all records marked 'unverified' until an admin checks the official source)")

	email, pw := strings.ToLower(os.Getenv("ADMIN_EMAIL")), os.Getenv("ADMIN_PASSWORD")
	if email == "" || pw == "" {
		fmt.Println("ADMIN_EMAIL / ADMIN_PASSWORD not set: no admin created")
		return
	}
	if exists(gdb, &models.User{}, "email = ?", email) {
		fmt.Println("admin already exists:", email)
		return
	}
	must(security.ValidatePasswordStrength(pw))
	hash, err := security.HashPassword(pw)
	must(err)
	must(gdb.Create(&models.User{ID: models.NewID(), Email: email, FullName: "Administrator", PasswordHash: hash, Role: models.RoleAdmin,
		PreferredLang: "en", StateCode: "RJ", IsActive: true, CreatedAt: now, UpdatedAt: now}).Error)
	fmt.Println("admin created:", email)
}

func exists(tx *gorm.DB, model any, q string, args ...any) bool {
	var n int64
	tx.Model(model).Where(q, args...).Count(&n)
	return n > 0
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "seed failed:", err)
		os.Exit(1)
	}
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func loadEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			k = strings.TrimSpace(k)
			if _, set := os.LookupEnv(k); !set {
				_ = os.Setenv(k, strings.Trim(strings.TrimSpace(v), `"'`))
			}
		}
	}
}
