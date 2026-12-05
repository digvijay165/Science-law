// Package textsim measures similarity between OCR texts: a 64-bit SimHash for fast lookup and
// Jaccard similarity over word shingles for a precise score. Works for Hindi and English text.
package textsim

import (
	"hash/fnv"
	"math/bits"
	"strings"
	"unicode"
)

// Normalize lower-cases, keeps letters/digits (any script, incl. Devanagari marks) and collapses spaces.
func Normalize(s string) []string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Fields(b.String())
}

// Shingles returns the set of k-word shingles (k=3 by default, fewer if the text is short).
func Shingles(words []string, k int) map[string]struct{} {
	set := map[string]struct{}{}
	if len(words) == 0 {
		return set
	}
	if len(words) < k {
		k = len(words)
	}
	for i := 0; i+k <= len(words); i++ {
		set[strings.Join(words[i:i+k], " ")] = struct{}{}
	}
	return set
}

// Jaccard similarity of two shingle sets, 0..1.
func Jaccard(a, b map[string]struct{}) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if _, ok := b[k]; ok {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	return float64(inter) / float64(union)
}

// SimHash computes Charikar's 64-bit SimHash over 3-word shingles.
func SimHash(text string) uint64 {
	var v [64]int
	for sh := range Shingles(Normalize(text), 3) {
		h := fnv.New64a()
		_, _ = h.Write([]byte(sh))
		x := h.Sum64()
		for i := 0; i < 64; i++ {
			if x&(1<<uint(i)) != 0 {
				v[i]++
			} else {
				v[i]--
			}
		}
	}
	var out uint64
	for i := 0; i < 64; i++ {
		if v[i] > 0 {
			out |= 1 << uint(i)
		}
	}
	return out
}

// HammingSimilarity maps SimHash distance to 0..1.
func HammingSimilarity(a, b uint64) float64 { return 1 - float64(bits.OnesCount64(a^b))/64 }

// TextSimilarity is the precise score used in DocTrace reports.
func TextSimilarity(a, b string) float64 {
	return Jaccard(Shingles(Normalize(a), 3), Shingles(Normalize(b), 3))
}
