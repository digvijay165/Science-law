// Package ocr runs the Tesseract OCR command-line tool (installed separately, see README).
// If tesseract is not installed, every call returns ErrUnavailable — no fake text is produced.
package ocr

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var (
	ErrUnavailable = errors.New("OCR is unavailable: install Tesseract or set TESSERACT_PATH")
	ErrUnsupported = errors.New("OCR does not support this file type")
)

// Word is one recognised word with its bounding box in image pixels (from Tesseract's TSV output).
type Word struct {
	Text       string  `json:"text"`
	Left       int     `json:"left"`
	Top        int     `json:"top"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	Confidence float64 `json:"confidence"`
}

type Engine interface {
	Available() bool
	// Text returns the recognised text of an image (PNG/JPEG/WebP converted by caller) or PDF.
	Text(ctx context.Context, data []byte, mime string) (string, error)
	// Words returns word boxes for an image, used for image redaction.
	Words(ctx context.Context, data []byte) ([]Word, error)
}

type Tesseract struct {
	bin      string
	pdftoppm string
	langs    string
	timeout  time.Duration
}

// New finds the tesseract binary (explicit path or PATH) and optional pdftoppm (Poppler) for PDFs.
func New(binPath, langs, pdftoppmPath string) *Tesseract {
	t := &Tesseract{langs: langs, timeout: 90 * time.Second}
	if binPath == "" {
		binPath = "tesseract"
	}
	if p, err := exec.LookPath(binPath); err == nil {
		t.bin = p
	}
	if pdftoppmPath == "" {
		pdftoppmPath = "pdftoppm"
	}
	if p, err := exec.LookPath(pdftoppmPath); err == nil {
		t.pdftoppm = p
	}
	return t
}

func (t *Tesseract) Available() bool { return t.bin != "" }

func (t *Tesseract) Text(ctx context.Context, data []byte, mime string) (string, error) {
	if !t.Available() {
		return "", ErrUnavailable
	}
	switch {
	case strings.HasPrefix(mime, "image/"):
		out, err := t.run(ctx, data, "txt")
		return strings.TrimSpace(out), err
	case mime == "application/pdf":
		return t.pdfText(ctx, data)
	default:
		return "", ErrUnsupported
	}
}

func (t *Tesseract) Words(ctx context.Context, data []byte) ([]Word, error) {
	if !t.Available() {
		return nil, ErrUnavailable
	}
	out, err := t.run(ctx, data, "tsv")
	if err != nil {
		return nil, err
	}
	return ParseTSV(out)
}

// run writes the image to a private temp dir and calls: tesseract <in> stdout -l <langs> [tsv]
func (t *Tesseract) run(ctx context.Context, data []byte, format string) (string, error) {
	dir, err := os.MkdirTemp("", "legalease-ocr-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "in")
	if err := os.WriteFile(in, data, 0o600); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	args := []string{in, "stdout", "-l", t.langs}
	if format == "tsv" {
		args = append(args, "tsv")
	}
	cmd := exec.CommandContext(ctx, t.bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tesseract failed: %v: %s", err, firstLine(stderr.String()))
	}
	return stdout.String(), nil
}

// pdfText renders up to 5 pages with pdftoppm (Poppler) at 200 dpi, then OCRs each page.
func (t *Tesseract) pdfText(ctx context.Context, data []byte) (string, error) {
	if t.pdftoppm == "" {
		return "", fmt.Errorf("%w (PDF OCR also needs Poppler's pdftoppm)", ErrUnsupported)
	}
	dir, err := os.MkdirTemp("", "legalease-pdf-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "in.pdf")
	if err := os.WriteFile(in, data, 0o600); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, t.pdftoppm, "-r", "200", "-l", "5", "-png", in, filepath.Join(dir, "page"))
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("pdftoppm failed: %v: %s", err, firstLine(string(out)))
	}
	pages, _ := filepath.Glob(filepath.Join(dir, "page*.png"))
	var sb strings.Builder
	for _, p := range pages {
		img, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		txt, err := t.run(ctx, img, "txt")
		if err != nil {
			return "", err
		}
		sb.WriteString(txt)
		sb.WriteString("\n")
	}
	return strings.TrimSpace(sb.String()), nil
}

// ParseTSV parses Tesseract TSV output into words (level 5 rows with non-empty text).
func ParseTSV(tsv string) ([]Word, error) {
	r := csv.NewReader(strings.NewReader(tsv))
	r.Comma = '\t'
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	var words []Word
	header := true
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if header {
			header = false
			continue
		}
		if len(rec) < 12 || rec[0] != "5" || strings.TrimSpace(rec[11]) == "" {
			continue
		}
		left, _ := strconv.Atoi(rec[6])
		top, _ := strconv.Atoi(rec[7])
		w, _ := strconv.Atoi(rec[8])
		h, _ := strconv.Atoi(rec[9])
		conf, _ := strconv.ParseFloat(rec[10], 64)
		words = append(words, Word{Text: rec[11], Left: left, Top: top, Width: w, Height: h, Confidence: conf})
	}
	return words, nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
