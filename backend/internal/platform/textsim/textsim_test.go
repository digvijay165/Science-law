package textsim

import "testing"

func TestTextSimilarity(t *testing.T) {
	a := "I, Ramesh Kumar, son of Mohan Lal, resident of Jaipur, solemnly affirm that my date of birth is correct."
	b := "I, Ramesh  Kumar, son of Mohan Lal, resident of JAIPUR, solemnly affirm that my date of birth is correct!"
	c := "The monsoon session of the assembly discussed water supply schemes for western districts."
	if s := TextSimilarity(a, b); s < 0.9 {
		t.Fatalf("near-identical texts scored %.2f", s)
	}
	if s := TextSimilarity(a, c); s > 0.3 {
		t.Fatalf("unrelated texts scored %.2f", s)
	}
	if HammingSimilarity(SimHash(a), SimHash(b)) < 0.85 {
		t.Fatal("simhash of near-duplicates differs too much")
	}
}

func TestJaccardEdge(t *testing.T) {
	if Jaccard(nil, nil) != 0 && Jaccard(nil, nil) != 1 {
		t.Fatal("empty sets must not panic")
	}
}
