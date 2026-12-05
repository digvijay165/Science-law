package cybershield

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"github.com/rwcarlsen/goexif/exif"

	"legalease/backend/internal/platform/imaging"
)

// DocResult reports signs of editing or danger in an uploaded image or PDF.
// It never says a document is "fake" or "genuine": only an issuing authority can confirm that.
type DocResult struct {
	Kind     string             `json:"kind"` // image | pdf
	Score    int                `json:"score"`
	Verdict  string             `json:"verdict"`
	Reasons  []Reason           `json:"reasons"`
	ELA      *imaging.ELAResult `json:"ela,omitempty"`
	Metadata map[string]string  `json:"metadata"`
	Note     DisclaimerText     `json:"note"`
}

type DisclaimerText struct {
	En string `json:"en"`
	Hi string `json:"hi"`
}

var docNote = DisclaimerText{
	En: "These are automated signals, not proof. Only the issuing office can confirm whether a document or stamp is genuine.",
	Hi: "ये स्वचालित संकेत हैं, प्रमाण नहीं। दस्तावेज़ या स्टाम्प असली है या नहीं, यह केवल जारी करने वाला कार्यालय बता सकता है।",
}

var editingSoftware = []string{"photoshop", "gimp", "canva", "picsart", "snapseed", "pixlr", "paint.net", "affinity",
	"ilovepdf", "smallpdf", "sejda", "pdfescape", "foxit phantompdf", "acrobat pro", "inkscape", "lightroom", "remini", "meitu"}

// AnalyzeImage combines EXIF metadata checks with error level analysis.
func AnalyzeImage(data []byte) (DocResult, error) {
	res := DocResult{Kind: "image", Metadata: map[string]string{}, Note: docNote}
	add := func(code string, w int, en, hi string) {
		res.Reasons = append(res.Reasons, Reason{Code: code, Weight: w, En: en, Hi: hi})
		res.Score += w
	}
	img, format, err := imaging.Decode(data)
	if err != nil {
		return res, err
	}
	res.Metadata["format"] = format
	res.Metadata["width"] = strconv.Itoa(img.Bounds().Dx())
	res.Metadata["height"] = strconv.Itoa(img.Bounds().Dy())

	if x, err := exif.Decode(bytes.NewReader(data)); err == nil {
		get := func(n exif.FieldName) string {
			if t, err := x.Get(n); err == nil {
				s, _ := t.StringVal()
				return strings.TrimSpace(s)
			}
			return ""
		}
		sw := get(exif.Software)
		res.Metadata["software"] = sw
		res.Metadata["camera"] = strings.TrimSpace(get(exif.Make) + " " + get(exif.Model))
		orig, mod := get(exif.DateTimeOriginal), get(exif.DateTime)
		res.Metadata["dateTaken"] = orig
		res.Metadata["dateModified"] = mod
		if _, _, err := x.LatLong(); err == nil {
			res.Metadata["gps"] = "present"
			add("gps_present", 0, "The photo contains GPS location. Remove it before sharing.", "फ़ोटो में GPS लोकेशन है। साझा करने से पहले हटाएं।")
		}
		lsw := strings.ToLower(sw)
		for _, s := range editingSoftware {
			if strings.Contains(lsw, s) {
				add("edited_with_software", 30, "Saved with editing software ("+sw+").", "एडिटिंग सॉफ़्टवेयर से सेव किया गया ("+sw+")।")
				break
			}
		}
		if orig != "" && mod != "" && orig != mod {
			add("modified_after_capture", 15, "Was modified after the photo was taken.", "फ़ोटो लेने के बाद बदला गया।")
		}
	}

	if format == "jpeg" {
		ela, err := imaging.ELA(img)
		if err == nil {
			res.ELA = &ela
			if ela.Suspicious {
				add("ela_hotspots", 30, "Some regions recompress differently from the rest, which can mean pasted or edited areas.",
					"कुछ हिस्से बाकी से अलग तरह से कंप्रेस होते हैं, जो चिपकाए या बदले गए हिस्से का संकेत हो सकता है।")
			}
		}
	} else {
		add("ela_skipped", 0, "Error level analysis works on JPEG photos only; this file is "+format+".",
			"त्रुटि-स्तर विश्लेषण केवल JPEG पर काम करता है; यह फ़ाइल "+format+" है।")
	}
	res.Verdict = verdictFor(res.Score)
	return res, nil
}

var (
	rePDFProducer = regexp.MustCompile(`/Producer\s*\(([^)]{0,120})\)`)
	rePDFCreator  = regexp.MustCompile(`/Creator\s*\(([^)]{0,120})\)`)
	rePDFCreated  = regexp.MustCompile(`/CreationDate\s*\(D:(\d{8,14})`)
	rePDFModified = regexp.MustCompile(`/ModDate\s*\(D:(\d{8,14})`)
	rePDFPage     = regexp.MustCompile(`/Type\s*/Page[^s]`)
)

// AnalyzePDF looks for active content (JavaScript, auto-actions, embedded files) and editing traces.
// It reads the raw bytes only; it never renders or executes the PDF.
func AnalyzePDF(data []byte) DocResult {
	res := DocResult{Kind: "pdf", Metadata: map[string]string{}, Note: docNote}
	add := func(code string, w int, en, hi string) {
		res.Reasons = append(res.Reasons, Reason{Code: code, Weight: w, En: en, Hi: hi})
		res.Score += w
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		add("not_pdf", 40, "The file says it is a PDF but does not start like one.", "फ़ाइल PDF होने का दावा करती है पर PDF जैसी शुरू नहीं होती।")
	}
	if m := rePDFProducer.FindSubmatch(data); m != nil {
		res.Metadata["producer"] = string(m[1])
	}
	if m := rePDFCreator.FindSubmatch(data); m != nil {
		res.Metadata["creator"] = string(m[1])
	}
	created, modified := "", ""
	if m := rePDFCreated.FindSubmatch(data); m != nil {
		created = string(m[1])
		res.Metadata["created"] = created
	}
	if m := rePDFModified.FindSubmatch(data); m != nil {
		modified = string(m[1])
		res.Metadata["modified"] = modified
	}
	res.Metadata["pages"] = strconv.Itoa(len(rePDFPage.FindAll(data, -1)))
	res.Metadata["encrypted"] = strconv.FormatBool(bytes.Contains(data, []byte("/Encrypt")))

	for _, tok := range []struct{ t, code, en, hi string }{
		{"/JavaScript", "pdf_javascript", "Contains JavaScript, which normal certificates never need.", "इसमें JavaScript है, जिसकी सामान्य प्रमाणपत्र में ज़रूरत नहीं होती।"},
		{"/JS", "pdf_javascript", "Contains JavaScript, which normal certificates never need.", "इसमें JavaScript है, जिसकी सामान्य प्रमाणपत्र में ज़रूरत नहीं होती।"},
		{"/Launch", "pdf_launch", "Tries to launch a program when opened.", "खोलने पर कोई प्रोग्राम चलाने की कोशिश करता है।"},
		{"/EmbeddedFile", "pdf_embedded", "Has another file hidden inside it.", "इसके अंदर कोई दूसरी फ़ाइल छिपी है।"},
		{"/OpenAction", "pdf_openaction", "Runs an action automatically when opened.", "खोलते ही अपने आप कोई क्रिया चलाता है।"},
		{"/AA", "pdf_openaction", "Runs an action automatically when opened.", "खोलते ही अपने आप कोई क्रिया चलाता है।"},
		{"/SubmitForm", "pdf_submitform", "Can send form data to a website.", "फ़ॉर्म डेटा किसी वेबसाइट पर भेज सकता है।"},
	} {
		if bytes.Contains(data, []byte(tok.t)) && !hasReason(res.Reasons, tok.code) {
			w := 25
			if tok.code == "pdf_launch" || tok.code == "pdf_javascript" {
				w = 40
			}
			add(tok.code, w, tok.en, tok.hi)
		}
	}
	if n := bytes.Count(data, []byte("%%EOF")); n > 1 {
		add("incremental_updates", 10*min(n-1, 3), strconv.Itoa(n-1)+" later edit(s) were appended to the original file.",
			"मूल फ़ाइल में बाद में "+strconv.Itoa(n-1)+" बदलाव जोड़े गए।")
	}
	tools := strings.ToLower(res.Metadata["producer"] + " " + res.Metadata["creator"])
	for _, s := range editingSoftware {
		if strings.Contains(tools, s) {
			add("pdf_edited_with", 20, "Produced or edited with "+s+".", s+" से बनाया या बदला गया।")
			break
		}
	}
	if created != "" && modified != "" && len(created) >= 8 && len(modified) >= 8 && created[:8] != modified[:8] {
		add("pdf_modified_later", 10, "Was modified on a different day from when it was created.", "बनाए जाने के दिन के बाद किसी और दिन बदला गया।")
	}
	res.Verdict = verdictFor(res.Score)
	return res
}

func hasReason(rs []Reason, code string) bool {
	for _, r := range rs {
		if r.Code == code {
			return true
		}
	}
	return false
}

func verdictFor(score int) string {
	switch {
	case score >= 60:
		return "dangerous"
	case score >= 25:
		return "suspicious"
	default:
		return "unknown" // no signs found ≠ genuine
	}
}
