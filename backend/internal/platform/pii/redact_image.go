package pii

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"

	"legalease/backend/internal/platform/ocr"
)

// Box is an area to black out, in image pixels.
type Box struct {
	Kind Kind            `json:"kind"`
	Rect image.Rectangle `json:"rect"`
}

// FindBoxes joins OCR words into one line of text (remembering which word each byte came from),
// runs Detect on it, and returns the union rectangle of the words each finding covers.
// This catches identifiers split across words, such as "1234 5678 9012".
func FindBoxes(words []ocr.Word) []Box {
	if len(words) == 0 {
		return nil
	}
	var sb strings.Builder
	owner := make([]int, 0, 256) // byte index -> word index (-1 for separators)
	for i, w := range words {
		if i > 0 {
			sb.WriteByte(' ')
			owner = append(owner, -1)
		}
		sb.WriteString(w.Text)
		for range len(w.Text) {
			owner = append(owner, i)
		}
	}
	var boxes []Box
	for _, f := range Detect(sb.String()) {
		var r image.Rectangle
		first := true
		for p := f.Start; p < f.End && p < len(owner); p++ {
			wi := owner[p]
			if wi < 0 {
				continue
			}
			w := words[wi]
			wr := image.Rect(w.Left, w.Top, w.Left+w.Width, w.Top+w.Height)
			if first {
				r, first = wr, false
			} else {
				r = r.Union(wr)
			}
		}
		if !first {
			boxes = append(boxes, Box{Kind: f.Kind, Rect: r.Inset(-3)})
		}
	}
	return boxes
}

// BlackOut draws solid black boxes over img and returns a PNG. The original pixels are replaced,
// not hidden in a layer, so the redaction cannot be undone by the recipient. Metadata (EXIF, GPS)
// is not carried over because the image is re-encoded from pixels.
func BlackOut(img image.Image, boxes []Box) ([]byte, error) {
	b := img.Bounds()
	out := image.NewRGBA(b)
	draw.Draw(out, b, img, b.Min, draw.Src)
	black := image.NewUniform(color.Black)
	for _, bx := range boxes {
		draw.Draw(out, bx.Rect.Add(b.Min).Intersect(b), black, image.Point{}, draw.Src)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
