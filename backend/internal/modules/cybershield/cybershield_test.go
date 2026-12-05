package cybershield

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func analyzer(t *testing.T) *URLAnalyzer {
	allow, err := LoadAllowlist("")
	if err != nil {
		t.Fatal(err)
	}
	return NewURLAnalyzer(allow, "", false) // no network lookups in tests
}

func TestOfficialDomains(t *testing.T) {
	a := analyzer(t)
	for _, u := range []string{"https://emitra.rajasthan.gov.in/", "https://pmkisan.gov.in", "https://www.india.gov.in/x"} {
		r := a.Analyze(context.Background(), u)
		if !r.Official || r.Verdict != "safe" || r.Fetched {
			t.Errorf("%s: %+v", u, r)
		}
	}
	// lookalike: gov.in appears but is not the suffix
	r := a.Analyze(context.Background(), "http://emitra.rajasthan.gov.in.verify-kyc.xyz/login")
	if r.Official || r.Verdict == "safe" {
		t.Fatalf("lookalike treated as official: %+v", r)
	}
}

func TestSuspiciousURLSignals(t *testing.T) {
	a := analyzer(t)
	cases := []string{
		"http://192.168.10.5/sbi/login",
		"http://xn--sbi-kyc-9za.com/update",
		"https://sbi-kyc-update.top/verify?account=1",
		"https://bit.ly/3abcde",
	}
	for _, u := range cases {
		r := a.Analyze(context.Background(), u)
		if r.Verdict == "safe" || r.Score == 0 {
			t.Errorf("%s judged safe: %+v", u, r)
		}
	}
}

func TestMessageScam(t *testing.T) {
	a := analyzer(t)
	r := a.AnalyzeMessage(context.Background(), "Dear customer your SBI account will be blocked today. Update KYC now at http://sbi-kyc.top and share OTP")
	if r.Verdict == "safe" || r.Score < 40 || len(r.Links) != 1 {
		t.Fatalf("scam message not flagged: %+v", r)
	}
	hi := a.AnalyzeMessage(context.Background(), "बधाई हो! आपने 25 लाख की लॉटरी जीती है, प्रोसेसिंग फीस जमा करें")
	if hi.Verdict == "safe" {
		t.Fatalf("Hindi lottery scam not flagged: %+v", hi)
	}
	ok := a.AnalyzeMessage(context.Background(), "Your application for income certificate has been received. Track at https://emitra.rajasthan.gov.in")
	if ok.Verdict == "dangerous" {
		t.Fatalf("benign message flagged dangerous: %+v", ok)
	}
}

func TestUPIRefundQR(t *testing.T) {
	a := analyzer(t)
	r := a.AnalyzeQRPayload(context.Background(), "upi://pay?pa=refund.desk@okaxis&pn=Refund%20Desk&am=4999&tn=refund%20cashback")
	if r.Type != "upi" || r.UPI == nil || r.UPI.Amount != 4999 || r.Verdict == "safe" {
		t.Fatalf("refund QR not flagged: %+v", r)
	}
}

func TestDecodeQRRoundTrip(t *testing.T) {
	bm, err := qrcode.NewQRCodeWriter().Encode("https://pmkisan.gov.in", gozxing.BarcodeFormat_QR_CODE, 256, 256, nil)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, bm)
	img, _, _ := image.Decode(&buf)
	got, err := DecodeQR(img)
	if err != nil || got != "https://pmkisan.gov.in" {
		t.Fatalf("decode: %q %v", got, err)
	}
}

func TestAnalyzePDFActiveContent(t *testing.T) {
	pdf := []byte("%PDF-1.7\n1 0 obj << /Type /Catalog /OpenAction 2 0 R >> endobj\n2 0 obj << /S /JavaScript /JS (app.alert(1)) >> endobj\n%%EOF\n")
	r := AnalyzePDF(pdf)
	if r.Score == 0 || r.Verdict == "safe" {
		t.Fatalf("PDF with JavaScript not flagged: %+v", r)
	}
	clean := AnalyzePDF([]byte("%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\n%%EOF\n"))
	if clean.Score >= r.Score {
		t.Fatal("clean PDF scored as high as an active one")
	}
}
