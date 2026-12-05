package imaging

import (
	"image"
	"image/color"
	"testing"
)

func gradient(w, h int, invert bool) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8((x*255/w + y*255/h) / 2)
			if (x/16+y/16)%2 == 0 {
				v /= 2
			}
			if invert {
				v = 255 - v
			}
			img.SetGray(x, y, color.Gray{v})
		}
	}
	return img
}

func scale(src *image.Gray, w, h int) *image.Gray {
	b := src.Bounds()
	dst := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.SetGray(x, y, src.GrayAt(x*b.Dx()/w, y*b.Dy()/h))
		}
	}
	return dst
}

func TestPHashResizeStable(t *testing.T) {
	a := gradient(256, 256, false)
	b := scale(a, 128, 128)
	if d := Hamming(PHash(a), PHash(b)); d > 6 {
		t.Fatalf("resized copy too far: %d", d)
	}
	if d := Hamming(PHash(a), PHash(gradient(256, 256, true))); d < 20 {
		t.Fatalf("inverted image too close: %d", d)
	}
}

func TestHashHexRoundTrip(t *testing.T) {
	h := uint64(0xdeadbeef01234567)
	got, err := ParseHash(HashHex(h))
	if err != nil || got != h || Similarity(h, h) != 1 {
		t.Fatal("hex round trip")
	}
}
