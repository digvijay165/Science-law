package ocr

import "testing"

func TestParseTSV(t *testing.T) {
	tsv := "level\tpage_num\tblock_num\tpar_num\tline_num\tword_num\tleft\ttop\twidth\theight\tconf\ttext\n" +
		"1\t1\t0\t0\t0\t0\t0\t0\t800\t600\t-1\t\n" +
		"5\t1\t1\t1\t1\t1\t10\t20\t50\t12\t96.5\tAadhaar\n" +
		"5\t1\t1\t1\t1\t2\t70\t20\t40\t12\t91\t2341\n" +
		"5\t1\t1\t1\t1\t3\t0\t0\t0\t0\t-1\t \n"
	w, err := ParseTSV(tsv)
	if err != nil {
		t.Fatal(err)
	}
	if len(w) != 2 || w[0].Text != "Aadhaar" || w[1].Left != 70 || w[0].Confidence != 96.5 {
		t.Fatalf("unexpected words: %+v", w)
	}
}

func TestUnavailableEngine(t *testing.T) {
	e := New("definitely-not-tesseract-xyz", "eng", "")
	if e.Available() {
		t.Skip("binary unexpectedly found")
	}
	if _, err := e.Text(nil, []byte("x"), "image/png"); err == nil {
		t.Fatal("unavailable OCR must return an error, not empty text")
	}
}
