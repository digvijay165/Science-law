package cybershield

import (
	"context"
	"errors"
	"image"
	"net/url"
	"strconv"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

type UPIInfo struct {
	PayeeVPA  string  `json:"payeeVpa"`
	PayeeName string  `json:"payeeName"`
	Amount    float64 `json:"amount,omitempty"`
	Note      string  `json:"note,omitempty"`
	Mode      string  `json:"mode"` // pay | collect | unknown
}

type QRResult struct {
	Payload string     `json:"payload"`
	Type    string     `json:"type"` // url | upi | text | wifi | tel | sms
	Score   int        `json:"score"`
	Verdict string     `json:"verdict"`
	Reasons []Reason   `json:"reasons"`
	URL     *URLResult `json:"url,omitempty"`
	UPI     *UPIInfo   `json:"upi,omitempty"`
}

var ErrNoQR = errors.New("no QR code found in the image")

// DecodeQR finds and decodes a QR code in an image (pure Go, ZXing port).
func DecodeQR(img image.Image) (string, error) {
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", err
	}
	hints := map[gozxing.DecodeHintType]any{gozxing.DecodeHintType_TRY_HARDER: true}
	res, err := qrcode.NewQRCodeReader().Decode(bmp, hints)
	if err != nil {
		return "", ErrNoQR
	}
	return res.GetText(), nil
}

// AnalyzeQRPayload explains where a QR code leads, without opening it.
// The key fraud pattern in India: "scan this QR to RECEIVE money" — scanning a UPI QR only ever
// SENDS money from your account.
func (a *URLAnalyzer) AnalyzeQRPayload(ctx context.Context, payload string) QRResult {
	r := QRResult{Payload: payload}
	add := func(code string, w int, en, hi string) {
		r.Reasons = append(r.Reasons, Reason{Code: code, Weight: w, En: en, Hi: hi})
		r.Score += w
	}
	p := strings.TrimSpace(payload)
	lower := strings.ToLower(p)
	switch {
	case strings.HasPrefix(lower, "upi://"):
		r.Type = "upi"
		info := parseUPI(p)
		r.UPI = &info
		add("upi_sends_money", 0, "This QR code PAYS money from your account. Scanning a QR never gives you money.",
			"यह QR कोड आपके खाते से पैसे भेजता है। QR स्कैन करने से कभी पैसे नहीं मिलते।")
		if info.Amount > 0 {
			add("upi_amount", 15, "The amount is already filled in: ₹"+strconv.FormatFloat(info.Amount, 'f', 2, 64)+".",
				"राशि पहले से भरी है: ₹"+strconv.FormatFloat(info.Amount, 'f', 2, 64)+"।")
		}
		n := strings.ToLower(info.Note + " " + info.PayeeName)
		for _, w := range []string{"refund", "cashback", "prize", "reward", "lottery", "receive", "kyc", "verify", "rifund", "inaam"} {
			if strings.Contains(n, w) {
				add("upi_bait_note", 40, "The payment note says '"+w+"', a common trick: you will pay, not receive.",
					"भुगतान नोट में '"+w+"' लिखा है, यह आम चाल है: आप पैसे देंगे, पाएंगे नहीं।")
				break
			}
		}
		if info.PayeeVPA == "" {
			add("upi_no_payee", 30, "No payee UPI ID is given.", "भुगतान पाने वाले की UPI ID नहीं है।")
		}
		if info.Mode == "collect" {
			add("upi_collect", 30, "This is a collect request.", "यह पैसे मांगने (collect) का अनुरोध है।")
		}
	case strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || looksLikeHost(lower):
		r.Type = "url"
		u := a.Analyze(ctx, p)
		r.URL = &u
		r.Score = u.Score
		r.Reasons = append(r.Reasons, u.Reasons...)
	case strings.HasPrefix(lower, "wifi:"):
		r.Type = "wifi"
		add("wifi", 10, "Connects your phone to a Wi-Fi network. Avoid unknown public networks for banking.",
			"आपके फ़ोन को Wi-Fi से जोड़ता है। बैंकिंग के लिए अनजान नेटवर्क से बचें।")
	case strings.HasPrefix(lower, "tel:"), strings.HasPrefix(lower, "sms:"), strings.HasPrefix(lower, "smsto:"):
		r.Type = "tel"
		add("call_or_sms", 10, "Starts a call or SMS. Check the number before you continue.", "कॉल या SMS शुरू करता है। आगे बढ़ने से पहले नंबर जांचें।")
	default:
		r.Type = "text"
	}
	r.Score = max(0, min(100, r.Score))
	switch {
	case r.Score >= 60:
		r.Verdict = "dangerous"
	case r.Score >= 25:
		r.Verdict = "suspicious"
	case r.URL != nil:
		r.Verdict = r.URL.Verdict
	default:
		r.Verdict = "unknown"
	}
	return r
}

func parseUPI(p string) UPIInfo {
	info := UPIInfo{Mode: "unknown"}
	u, err := url.Parse(p)
	if err != nil {
		return info
	}
	switch strings.ToLower(u.Host + u.Opaque) {
	case "pay":
		info.Mode = "pay"
	case "collect":
		info.Mode = "collect"
	}
	q := u.Query()
	info.PayeeVPA = q.Get("pa")
	info.PayeeName = q.Get("pn")
	info.Note = q.Get("tn")
	if am, err := strconv.ParseFloat(q.Get("am"), 64); err == nil {
		info.Amount = am
	}
	return info
}

func looksLikeHost(s string) bool {
	return !strings.ContainsAny(s, " \n") && strings.Count(s, ".") >= 1 && len(s) < 300
}
