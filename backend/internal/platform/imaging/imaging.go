// Package imaging provides pure-Go image helpers: decoding, perceptual hashing (pHash) and
// error level analysis (ELA). No OpenCV or cgo is required, so it builds on any laptop.
package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif" // register decoders
	"image/jpeg"
	_ "image/png"
	"math"
	"math/bits"
	"strconv"

	_ "golang.org/x/image/webp"
)

// MaxPixels stops decompression bombs (a tiny file that decodes to a gigantic image).
const MaxPixels = 40_000_000

var ErrTooLarge = errors.New("image dimensions are too large")

// Decode checks the dimensions from the header first, then decodes.
func Decode(data []byte) (image.Image, string, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > MaxPixels {
		return nil, "", ErrTooLarge
	}
	img, format, err := image.Decode(bytes.NewReader(data))
	return img, format, err
}

// toGray resizes img to w×h greyscale using box sampling (good enough for hashing).
func toGray(img image.Image, w, h int) [][]float64 {
	b := img.Bounds()
	out := make([][]float64, h)
	for y := 0; y < h; y++ {
		out[y] = make([]float64, w)
		y0 := b.Min.Y + y*b.Dy()/h
		y1 := max(b.Min.Y+(y+1)*b.Dy()/h, y0+1)
		for x := 0; x < w; x++ {
			x0 := b.Min.X + x*b.Dx()/w
			x1 := max(b.Min.X+(x+1)*b.Dx()/w, x0+1)
			var sum float64
			var n int
			// sample at most 4×4 points per cell to bound cost on big images
			sy := max((y1-y0)/4, 1)
			sx := max((x1-x0)/4, 1)
			for yy := y0; yy < y1; yy += sy {
				for xx := x0; xx < x1; xx += sx {
					r, g, bb, _ := img.At(xx, yy).RGBA()
					sum += 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bb)
					n++
				}
			}
			out[y][x] = sum / float64(n) / 257.0
		}
	}
	return out
}

// PHash computes the classic 64-bit DCT perceptual hash:
// 32×32 greyscale → 2-D DCT → top-left 8×8 (minus DC) → bit = coefficient > median.
// Visually similar images (resized, recompressed, slightly edited) get hashes with a small
// Hamming distance; unrelated images differ in roughly 32 of 64 bits.
func PHash(img image.Image) uint64 {
	const n = 32
	px := toGray(img, n, n)
	dct := dct2D(px)
	vals := make([]float64, 0, 64)
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			vals = append(vals, dct[y][x])
		}
	}
	med := median(vals[1:]) // skip DC term
	var h uint64
	for i, v := range vals {
		if v > med {
			h |= 1 << uint(63-i)
		}
	}
	return h
}

func dct2D(in [][]float64) [][]float64 {
	n := len(in)
	cos := make([][]float64, n)
	for k := 0; k < n; k++ {
		cos[k] = make([]float64, n)
		for i := 0; i < n; i++ {
			cos[k][i] = math.Cos(float64(2*i+1) * float64(k) * math.Pi / float64(2*n))
		}
	}
	tmp := make([][]float64, n)
	for y := 0; y < n; y++ { // rows
		tmp[y] = make([]float64, n)
		for k := 0; k < n; k++ {
			var s float64
			for i := 0; i < n; i++ {
				s += in[y][i] * cos[k][i]
			}
			tmp[y][k] = s
		}
	}
	out := make([][]float64, n)
	for k := 0; k < n; k++ { // columns
		out[k] = make([]float64, n)
		for x := 0; x < n; x++ {
			var s float64
			for i := 0; i < n; i++ {
				s += tmp[i][x] * cos[k][i]
			}
			out[k][x] = s
		}
	}
	return out
}

func median(v []float64) float64 {
	c := append([]float64(nil), v...)
	// insertion sort: 63 values
	for i := 1; i < len(c); i++ {
		for j := i; j > 0 && c[j] < c[j-1]; j-- {
			c[j], c[j-1] = c[j-1], c[j]
		}
	}
	m := len(c) / 2
	if len(c)%2 == 0 {
		return (c[m-1] + c[m]) / 2
	}
	return c[m]
}

// Hamming returns the number of differing bits.
func Hamming(a, b uint64) int { return bits.OnesCount64(a ^ b) }

// HashHex / ParseHash convert a hash to and from a fixed 16-char hex string.
func HashHex(h uint64) string { return fmt.Sprintf("%016x", h) }

func ParseHash(s string) (uint64, error) { return strconv.ParseUint(s, 16, 64) }

// Similarity maps Hamming distance to 0..1 (1 = identical).
func Similarity(a, b uint64) float64 { return 1 - float64(Hamming(a, b))/64 }

// ELAResult summarises error level analysis.
type ELAResult struct {
	MeanError     float64 `json:"meanError"`     // average absolute difference (0..255)
	MaxBlockError float64 `json:"maxBlockError"` // worst 16×16 block average
	HotBlockRatio float64 `json:"hotBlockRatio"` // share of blocks far above the mean
	Suspicious    bool    `json:"suspicious"`
}

// ELA re-saves the image as JPEG at quality 90 and measures how much each 16×16 block changes.
// Regions pasted in from another source often recompress differently from the rest, showing up
// as "hot" blocks. ELA is only a signal: screenshots, resized images and heavy compression
// produce false positives, so results are reported as "signs", never as proof of forgery.
func ELA(img image.Image) (ELAResult, error) {
	b := img.Bounds()
	rgba := image.NewRGBA(b)
	draw.Draw(rgba, b, img, b.Min, draw.Src)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, rgba, &jpeg.Options{Quality: 90}); err != nil {
		return ELAResult{}, err
	}
	re, err := jpeg.Decode(&buf)
	if err != nil {
		return ELAResult{}, err
	}
	const bs = 16
	bw, bh := (b.Dx()+bs-1)/bs, (b.Dy()+bs-1)/bs
	if bw*bh == 0 {
		return ELAResult{}, errors.New("image too small")
	}
	blocks := make([]float64, 0, bw*bh)
	var total float64
	var count int
	for by := 0; by < bh; by++ {
		for bx := 0; bx < bw; bx++ {
			var s float64
			var n int
			for y := b.Min.Y + by*bs; y < min(b.Min.Y+(by+1)*bs, b.Max.Y); y += 2 {
				for x := b.Min.X + bx*bs; x < min(b.Min.X+(bx+1)*bs, b.Max.X); x += 2 {
					d := pixDiff(rgba.At(x, y), re.At(x, y))
					s += d
					n++
				}
			}
			if n > 0 {
				blocks = append(blocks, s/float64(n))
				total += s
				count += n
			}
		}
	}
	res := ELAResult{MeanError: total / float64(count)}
	var hot int
	for _, v := range blocks {
		res.MaxBlockError = math.Max(res.MaxBlockError, v)
		if v > 3*res.MeanError+4 {
			hot++
		}
	}
	res.HotBlockRatio = float64(hot) / float64(len(blocks))
	// Heuristic thresholds: a few clustered hot blocks on an otherwise calm image.
	res.Suspicious = res.HotBlockRatio > 0.005 && res.HotBlockRatio < 0.25 && res.MaxBlockError > 12
	return res, nil
}

func pixDiff(a, b color.Color) float64 {
	r1, g1, b1, _ := a.RGBA()
	r2, g2, b2, _ := b.RGBA()
	return (absDiff(r1, r2) + absDiff(g1, g2) + absDiff(b1, b2)) / 3 / 257
}

func absDiff(a, b uint32) float64 {
	if a > b {
		return float64(a - b)
	}
	return float64(b - a)
}
