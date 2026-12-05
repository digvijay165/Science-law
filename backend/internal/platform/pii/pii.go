// Package pii finds Indian personal identifiers in text and masks them.
// It is used before anything is logged, stored as a check record, or sent to an AI provider.
package pii

import (
	"regexp"
	"sort"
	"strings"
)

type Kind string

const (
	Aadhaar     Kind = "aadhaar"
	VID         Kind = "aadhaar_vid"
	PAN         Kind = "pan"
	Phone       Kind = "phone"
	Email       Kind = "email"
	IFSC        Kind = "ifsc"
	BankAccount Kind = "bank_account"
	Card        Kind = "card"
	OTP         Kind = "otp"
	VoterID     Kind = "voter_id"
	Passport    Kind = "passport"
	DOB         Kind = "dob"
)

// Finding is one detected identifier. Value is never returned by the API, only Masked.
type Finding struct {
	Kind   Kind   `json:"kind"`
	Start  int    `json:"start"` // byte offsets in the input
	End    int    `json:"end"`
	Masked string `json:"masked"`
	Value  string `json:"-"`
}

var (
	reAadhaar  = regexp.MustCompile(`\b[2-9]\d{3}[ -]?\d{4}[ -]?\d{4}\b`)
	reVID      = regexp.MustCompile(`\b\d{4}[ -]?\d{4}[ -]?\d{4}[ -]?\d{4}\b`)
	rePAN      = regexp.MustCompile(`\b[A-Z]{3}[ABCFGHLJPT][A-Z]\d{4}[A-Z]\b`)
	rePhone    = regexp.MustCompile(`(?:\+91[ -]?|\b0)?\b[6-9]\d{4}[ -]?\d{5}\b`)
	reEmail    = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)
	reIFSC     = regexp.MustCompile(`\b[A-Z]{4}0[A-Z0-9]{6}\b`)
	reCard     = regexp.MustCompile(`\b(?:\d[ -]?){12,18}\d\b`)
	reVoter    = regexp.MustCompile(`\b[A-Z]{3}\d{7}\b`)
	rePassport = regexp.MustCompile(`\b[A-PR-WY][1-9]\d\s?\d{4}[1-9]\b`)
	reDOB      = regexp.MustCompile(`\b(?:0?[1-9]|[12]\d|3[01])[/.-](?:0?[1-9]|1[0-2])[/.-](?:19|20)\d{2}\b`)
	// Account numbers and OTPs are only flagged when a keyword is nearby, to avoid masking every number.
	reAccount = regexp.MustCompile(`(?i)(?:a/?c|account|acct|खाता)(?:\s*(?:no\.?|number|संख्या))?\s*[:#-]?\s*(\d{9,18})\b`)
	reOTP     = regexp.MustCompile(`(?i)(?:otp|one[- ]time password|ओटीपी|code|कोड)\D{0,20}?(\d{4,8})\b`)
)

// Detect returns all findings, de-duplicated so overlapping matches keep the most specific kind.
func Detect(text string) []Finding {
	var out []Finding
	add := func(k Kind, s, e int) {
		v := text[s:e]
		out = append(out, Finding{Kind: k, Start: s, End: e, Value: v, Masked: mask(k, v)})
	}
	for _, m := range reVID.FindAllStringIndex(text, -1) {
		if verhoeffValid(digits(text[m[0]:m[1]])) { // the 16-digit Virtual ID also ends in a Verhoeff digit
			add(VID, m[0], m[1])
		}
	}
	for _, m := range reAadhaar.FindAllStringIndex(text, -1) {
		if ValidAadhaar(digits(text[m[0]:m[1]])) {
			add(Aadhaar, m[0], m[1])
		}
	}
	for _, m := range reCard.FindAllStringIndex(text, -1) {
		d := digits(text[m[0]:m[1]])
		if len(d) >= 13 && len(d) <= 19 && Luhn(d) {
			add(Card, m[0], m[1])
		}
	}
	simple := []struct {
		k  Kind
		re *regexp.Regexp
	}{{PAN, rePAN}, {Email, reEmail}, {IFSC, reIFSC}, {VoterID, reVoter}, {Passport, rePassport}, {DOB, reDOB}, {Phone, rePhone}}
	for _, s := range simple {
		for _, m := range s.re.FindAllStringIndex(text, -1) {
			add(s.k, m[0], m[1])
		}
	}
	for _, m := range reAccount.FindAllStringSubmatchIndex(text, -1) {
		add(BankAccount, m[2], m[3])
	}
	for _, m := range reOTP.FindAllStringSubmatchIndex(text, -1) {
		add(OTP, m[2], m[3])
	}
	return dedupe(out)
}

// priority: more specific / more sensitive kinds win when ranges overlap.
var priority = map[Kind]int{Aadhaar: 10, VID: 9, Card: 9, PAN: 8, BankAccount: 7, OTP: 7, Passport: 6, VoterID: 6, IFSC: 5, Email: 5, Phone: 4, DOB: 3}

func dedupe(in []Finding) []Finding {
	sort.SliceStable(in, func(i, j int) bool {
		if priority[in[i].Kind] != priority[in[j].Kind] {
			return priority[in[i].Kind] > priority[in[j].Kind]
		}
		return in[i].Start < in[j].Start
	})
	var kept []Finding
	for _, f := range in {
		overlap := false
		for _, k := range kept {
			if f.Start < k.End && k.Start < f.End {
				overlap = true
				break
			}
		}
		if !overlap {
			kept = append(kept, f)
		}
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].Start < kept[j].Start })
	return kept
}

// Redact replaces every finding with its masked form.
func Redact(text string) (string, []Finding) {
	fs := Detect(text)
	if len(fs) == 0 {
		return text, nil
	}
	var b strings.Builder
	prev := 0
	for _, f := range fs {
		b.WriteString(text[prev:f.Start])
		b.WriteString(f.Masked)
		prev = f.End
	}
	b.WriteString(text[prev:])
	return b.String(), fs
}

func mask(k Kind, v string) string {
	switch k {
	case Email:
		at := strings.IndexByte(v, '@')
		if at > 1 {
			return v[:1] + strings.Repeat("*", at-1) + v[at:]
		}
		return "***" + v[at:]
	case OTP:
		return "[OTP]"
	case DOB:
		return "[DOB]"
	case PAN, IFSC, VoterID, Passport:
		if len(v) > 4 {
			return strings.Repeat("X", len(v)-4) + v[len(v)-4:]
		}
	}
	d := digits(v)
	if len(d) > 4 {
		return strings.Repeat("X", len(d)-4) + d[len(d)-4:]
	}
	return strings.Repeat("X", len(v))
}

func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Verhoeff tables (used by UIDAI for the Aadhaar check digit).
var (
	vd = [10][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, {1, 2, 3, 4, 0, 6, 7, 8, 9, 5}, {2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
		{3, 4, 0, 1, 2, 8, 9, 5, 6, 7}, {4, 0, 1, 2, 3, 9, 5, 6, 7, 8}, {5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
		{6, 5, 9, 8, 7, 1, 0, 4, 3, 2}, {7, 6, 5, 9, 8, 2, 1, 0, 4, 3}, {8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
		{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
	}
	vp = [8][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, {1, 5, 7, 6, 2, 8, 3, 0, 9, 4}, {5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
		{8, 9, 1, 6, 0, 4, 3, 5, 2, 7}, {9, 4, 5, 3, 1, 2, 6, 8, 7, 0}, {4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
		{2, 7, 9, 3, 8, 0, 6, 4, 1, 5}, {7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
	}
)

// ValidAadhaar checks length, first digit (2–9) and the Verhoeff checksum.
// A valid checksum means "shaped like an Aadhaar number", not that it was issued.
func ValidAadhaar(d string) bool {
	return len(d) == 12 && d[0] >= '2' && verhoeffValid(d)
}

func verhoeffValid(d string) bool {
	if d == "" {
		return false
	}
	c := 0
	for i := 0; i < len(d); i++ {
		c = vd[c][vp[i%8][int(d[len(d)-1-i]-'0')]]
	}
	return c == 0
}

// Luhn validates payment card numbers.
func Luhn(d string) bool {
	sum, alt := 0, false
	for i := len(d) - 1; i >= 0; i-- {
		n := int(d[i] - '0')
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return sum%10 == 0
}
