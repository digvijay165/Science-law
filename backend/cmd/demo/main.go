// Command demo creates SYNTHETIC exhibition data: demo accounts, directory listings, tracked
// applications, a sample document in the locker, a DocTrace source with a "leaked" copy, and a
// folder of sample files (scam messages, QR codes, a PDF with JavaScript) to try in the UI.
//
// Everything it creates is fictional and labelled SYNTHETIC. Run it AFTER `go run ./cmd/seed`:
//
//	go run ./cmd/demo
//
// Re-running is safe: existing demo accounts are left unchanged.
package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"gorm.io/gorm"

	"legalease/backend/internal/app"
	"legalease/backend/internal/config"
	"legalease/backend/internal/db"
	"legalease/backend/internal/models"
	"legalease/backend/internal/security"
)

const demoDomain = "@demo.legalease.local"

func main() {
	loadEnv(".env")
	gin.SetMode(gin.ReleaseMode)
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	cfg, err := config.Load()
	must(err)
	gdb, err := db.Open(cfg.DBPath)
	must(err)
	must(db.Migrate(gdb))
	a, err := app.New(cfg, gdb, log, app.Options{})
	must(err)
	ctx := context.Background()
	now := time.Now().UTC()

	pw := os.Getenv("DEMO_PASSWORD")
	if pw == "" {
		pw = "Demo-pass-2026"
	}
	must(security.ValidatePasswordStrength(pw))

	var states int64
	gdb.Model(&models.State{}).Count(&states)
	if states == 0 {
		fmt.Fprintln(os.Stderr, "run `go run ./cmd/seed` first")
		os.Exit(1)
	}

	citizen := user(gdb, "citizen"+demoDomain, "Asha Meena (demo)", models.RoleUser, "hi", pw)
	notary := user(gdb, "notary"+demoDomain, "Adv. R. Sharma (demo)", models.RoleNotary, "en", pw)
	vendor := user(gdb, "vendor"+demoDomain, "K. Joshi Stamp Vendor (demo)", models.RoleVendor, "hi", pw)

	districts := map[string]string{}
	var ds []models.District
	gdb.Where("state_code = ?", "RJ").Find(&ds)
	for _, d := range ds {
		districts[d.NameEn] = d.ID
	}

	// Directory: verified fictional listings, plus the notary's own listing waiting for review.
	listing := func(owner *string, kind, name, district, status string, n int) {
		var cnt int64
		gdb.Model(&models.DirectoryListing{}).Where("name = ?", name).Count(&cnt)
		if cnt > 0 {
			return
		}
		did := districts[district]
		l := models.DirectoryListing{ID: models.NewID(), OwnerUserID: owner, Kind: kind, Name: name, StateCode: "RJ", DistrictID: &did,
			Address: fmt.Sprintf("Shop %d, Demo Market, %s (SYNTHETIC)", n, district), Phone: fmt.Sprintf("90000000%02d", n),
			Languages: "hi,en", LicenceNo: fmt.Sprintf("DEMO-%s-%03d", strings.ToUpper(kind[:3]), n), LicenceAuthority: "Synthetic data – not a real licence",
			VerificationStatus: status, CreatedAt: now, UpdatedAt: now}
		if status == "verified" {
			l.VerifiedOn = &now
		}
		must(gdb.Create(&l).Error)
	}
	listing(nil, "notary", "Demo Notary Services – Jaipur", "Jaipur", "verified", 1)
	listing(nil, "notary", "Demo Notary Desk – Jodhpur", "Jodhpur", "verified", 2)
	listing(nil, "notary", "Demo Legal & Notary – Udaipur", "Udaipur", "verified", 3)
	listing(nil, "stamp_vendor", "Demo Stamp Vendor – Jaipur Collectorate", "Jaipur", "verified", 4)
	listing(nil, "stamp_vendor", "Demo Stamp Paper Counter – Kota", "Kota", "verified", 5)
	listing(&notary, "notary", "Adv. R. Sharma Notary (demo, awaiting review)", "Ajmer", "pending", 6)
	listing(&vendor, "stamp_vendor", "K. Joshi Stamp Vendor (demo, awaiting review)", "Sikar", "pending", 7)

	// Applications with reminders.
	var apps int64
	gdb.Model(&models.Application{}).Where("user_id = ?", citizen).Count(&apps)
	if apps == 0 {
		day := func(d int) *time.Time { t := now.AddDate(0, 0, d).Truncate(24 * time.Hour); return &t }
		for _, ap := range []models.Application{
			{Title: "Income certificate (demo)", Department: "e-Mitra, Rajasthan", PortalURL: "https://emitra.rajasthan.gov.in", ReferenceNo: "DEMO-INC-1001", Status: "in_review", SubmittedOn: day(-6), ExpectedBy: day(4)},
			{Title: "Post-matric scholarship (demo)", Department: "SJE Rajasthan", PortalURL: "https://sso.rajasthan.gov.in", ReferenceNo: "DEMO-SCH-2002", Status: "submitted", SubmittedOn: day(-2), ExpectedBy: day(30)},
			{Title: "Domicile certificate (demo)", Department: "e-Mitra, Rajasthan", ReferenceNo: "DEMO-DOM-3003", Status: "approved", SubmittedOn: day(-40)},
		} {
			ap.ID, ap.UserID, ap.CreatedAt, ap.UpdatedAt = models.NewID(), citizen, now, now
			ap.Notes = "Synthetic exhibition data."
			must(gdb.Create(&ap).Error)
			if ap.ExpectedBy != nil {
				id := ap.ID
				must(gdb.Create(&models.Reminder{ID: models.NewID(), UserID: citizen, ApplicationID: &id, Title: "Check status: " + ap.Title,
					DueAt: ap.ExpectedBy.Add(-24 * time.Hour), CreatedAt: now}).Error)
			}
		}
		must(gdb.Create(&models.Alert{ID: models.NewID(), UserID: citizen, Kind: "info", Title: "Welcome to the LegalEase AI demo",
			Body: "This account contains synthetic data only.", CreatedAt: now}).Error)
	}

	// Sample files for the exhibition.
	out := "demo-files"
	must(os.MkdirAll(out, 0o755))
	cert := syntheticCertificate()
	write(out, "sample-income-certificate-SYNTHETIC.png", encPNG(cert))
	leak := encJPEG(shrink(cert, 2), 70) // a re-compressed, resized "leaked" copy
	write(out, "leaked-copy-SYNTHETIC.jpg", leak)
	write(out, "qr-upi-refund-SCAM-example.png", qrPNG("upi://pay?pa=refund.helpdesk@okaxis&pn=Refund%20Helpdesk&am=4999&tn=Refund%20cashback%20receive"))
	write(out, "qr-official-pmkisan.png", qrPNG("https://pmkisan.gov.in"))
	write(out, "qr-fake-emitra-login.png", qrPNG("http://emitra.rajasthan.gov.in.kyc-update.top/login"))
	write(out, "pdf-with-javascript-SYNTHETIC.pdf", []byte("%PDF-1.7\n1 0 obj << /Type /Catalog /OpenAction 2 0 R >> endobj\n2 0 obj << /S /JavaScript /JS (app.alert('demo')) >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n"))
	write(out, "scam-messages.txt", []byte(scamMessages))
	write(out, "links-to-check.txt", []byte(linksToCheck))

	// DocTrace demo source: a local folder an admin "received" containing the leaked copy and an unrelated file.
	srcDir, _ := filepath.Abs(filepath.Join("data", "doctrace-demo-source"))
	must(os.MkdirAll(srcDir, 0o700))
	write(srcDir, "forwarded-image-001.jpg", leak)
	write(srcDir, "unrelated-notice.png", encPNG(unrelatedImage()))

	var docCount int64
	gdb.Model(&models.Document{}).Where("user_id = ?", citizen).Count(&docCount)
	if docCount == 0 {
		res, err := a.Docs.Upload(ctx, citizen, "income-certificate-SYNTHETIC.png", encPNG(cert))
		must(err)
		exp := now.AddDate(0, 0, 20)
		gdb.Model(&models.Document{}).Where("id = ?", res.Document.ID).Updates(map[string]any{"category": "income_certificate", "expires_on": exp})

		src := models.DocTraceSource{ID: models.NewID(), Name: "Demo: files received with a complaint (SYNTHETIC)", Kind: "local_folder", Location: srcDir,
			TermsNote: "Synthetic exhibition folder on this computer. Contains no real personal data.", Enabled: true, CreatedAt: now}
		must(gdb.Create(&src).Error)
		n, err := a.Monitor.Index.Sync(ctx, &src)
		must(err)
		gdb.Model(&src).Update("last_synced", now)
		mon := models.DocTraceMonitor{ID: models.NewID(), UserID: citizen, DocumentID: res.Document.ID, Label: "My income certificate (demo)", IsActive: true, CreatedAt: now}
		must(gdb.Create(&mon).Error)
		run, matches, err := a.Monitor.Run(ctx, &mon)
		must(err)
		fmt.Printf("DocTrace: indexed %d demo files, first run found %d possible copies (run %s)\n", n, len(matches), run.ID)
	}

	fmt.Println("\nDemo data ready. All of it is SYNTHETIC.")
	fmt.Println("  Citizen : citizen" + demoDomain)
	fmt.Println("  Notary  : notary" + demoDomain)
	fmt.Println("  Vendor  : vendor" + demoDomain)
	fmt.Println("  Password: the DEMO_PASSWORD from .env (default Demo-pass-2026)")
	fmt.Println("  Admin   : ADMIN_EMAIL / ADMIN_PASSWORD from .env")
	fmt.Println("  Sample files to upload in the UI: backend/" + out + "/")
}

func user(gdb *gorm.DB, email, name, role, lang, pw string) string {
	var u models.User
	if gdb.First(&u, "email = ?", email).Error == nil {
		return u.ID
	}
	hash, err := security.HashPassword(pw)
	must(err)
	now := time.Now().UTC()
	u = models.User{ID: models.NewID(), Email: email, FullName: name, PasswordHash: hash, Role: role, PreferredLang: lang, StateCode: "RJ", IsActive: true, CreatedAt: now, UpdatedAt: now}
	must(gdb.Create(&u).Error)
	return u.ID
}

// ───── synthetic images ─────

func canvas(w, h int, bg color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	return img
}

func text(img *image.RGBA, x, y int, s string, c color.Color) {
	d := &font.Drawer{Dst: img, Src: image.NewUniform(c), Face: basicfont.Face7x13, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

func rect(img *image.RGBA, r image.Rectangle, c color.Color) {
	draw.Draw(img, r, &image.Uniform{c}, image.Point{}, draw.Src)
}

// scale3 enlarges a small drawing so the 7x13 font is readable (and OCR-able).
func scale(src *image.RGBA, k int) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx()*k, b.Dy()*k))
	for y := 0; y < b.Dy()*k; y++ {
		for x := 0; x < b.Dx()*k; x++ {
			dst.Set(x, y, src.At(x/k, y/k))
		}
	}
	return dst
}

func shrink(src *image.RGBA, k int) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx()/k, b.Dy()/k))
	for y := 0; y < b.Dy()/k; y++ {
		for x := 0; x < b.Dx()/k; x++ {
			dst.Set(x, y, src.At(x*k, y*k))
		}
	}
	return dst
}

func syntheticCertificate() *image.RGBA {
	ink, red, navy := color.RGBA{30, 30, 30, 255}, color.RGBA{190, 30, 30, 255}, color.RGBA{20, 50, 110, 255}
	img := canvas(300, 200, color.RGBA{255, 252, 240, 255})
	rect(img, image.Rect(0, 0, 300, 22), navy)
	text(img, 8, 15, "SAMPLE STATE GOVERNMENT  (SYNTHETIC)", color.White)
	text(img, 70, 42, "INCOME CERTIFICATE", ink)
	rect(img, image.Rect(70, 45, 196, 46), ink)
	for i, l := range []string{
		"Certificate No: DEMO/INC/2026/0042",
		"Name   : Asha Meena (FICTIONAL)",
		"Father : Ramesh Meena",
		"Address: Demo Colony, Jaipur",
		"Annual family income: Rs 1,80,000",
		"Valid until: 31-03-2027",
	} {
		text(img, 12, 66+i*16, l, ink)
	}
	rect(img, image.Rect(220, 120, 290, 190), color.RGBA{235, 225, 255, 255})
	text(img, 226, 150, "DEMO", navy)
	text(img, 226, 165, "SEAL", navy)
	text(img, 10, 194, "NOT A REAL DOCUMENT", red)
	return scale(img, 3)
}

func unrelatedImage() *image.RGBA {
	img := canvas(300, 200, color.RGBA{230, 245, 235, 255})
	rect(img, image.Rect(20, 20, 280, 60), color.RGBA{40, 120, 70, 255})
	text(img, 30, 45, "PUBLIC NOTICE: WATER SUPPLY", color.White)
	for i := 0; i < 6; i++ {
		rect(img, image.Rect(20+i*45, 90, 50+i*45, 180-i*10), color.RGBA{uint8(60 + 30*i), 140, 200, 255})
	}
	return scale(img, 3)
}

func qrPNG(payload string) []byte {
	bm, err := qrcode.NewQRCodeWriter().Encode(payload, gozxing.BarcodeFormat_QR_CODE, 360, 360, nil)
	must(err)
	var buf bytes.Buffer
	must(png.Encode(&buf, bm))
	return buf.Bytes()
}

func encPNG(img image.Image) []byte {
	var buf bytes.Buffer
	must(png.Encode(&buf, img))
	return buf.Bytes()
}

func encJPEG(img image.Image, q int) []byte {
	var buf bytes.Buffer
	must(jpeg.Encode(&buf, img, &jpeg.Options{Quality: q}))
	return buf.Bytes()
}

func write(dir, name string, data []byte) {
	must(os.WriteFile(filepath.Join(dir, name), data, 0o644))
}

const scamMessages = `SYNTHETIC SCAM MESSAGES FOR THE EXHIBITION (copy one into CyberShield → Message check)

1) Dear customer your SBI account will be blocked today. Update KYC now at http://sbi-kyc-update.top and share the OTP.
2) Aapka bijli connection aaj raat 9:30 baje kat jayega. Turant call karein 9876500000.
3) बधाई हो! आपने 25 लाख की KBC लॉटरी जीती है। प्रोसेसिंग फीस ₹4,999 जमा करें।
4) PM Kisan ki agli kist rukne wali hai. e-KYC ke liye is link par jaayein: http://pmkisan-gov.in.ekyc-verify.xyz
5) Your parcel is held at customs. Pay Rs 49 at https://bit.ly/3xYzAbc to release it.

SAFE EXAMPLE (should not be flagged as dangerous)
6) Your application for income certificate has been received. Track it at https://emitra.rajasthan.gov.in
`

const linksToCheck = `LINKS FOR THE FAKE WEBSITE CHECKER (SYNTHETIC EXAMPLES)

Official:
  https://emitra.rajasthan.gov.in
  https://pmkisan.gov.in
  https://www.india.gov.in

Fake / suspicious:
  http://sso.rajasthan.gov.in.login-verify.xyz
  http://pmkisan-gov.in.ekyc-verify.xyz
  http://192.168.10.5/sbi/login
  https://bit.ly/3xYzAbc
`

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo failed:", err)
		os.Exit(1)
	}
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
