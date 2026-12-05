package pii

import (
	"strings"
	"testing"
)

// aadhaarLike builds a Verhoeff-valid 12-digit test number (not a real person's).
func aadhaarLike(prefix string) string {
	for d := '0'; d <= '9'; d++ {
		if s := prefix + string(d); verhoeffValid(s) {
			return s
		}
	}
	panic("unreachable")
}

func TestVerhoeffAndAadhaar(t *testing.T) {
	n := aadhaarLike("23412341234")
	if !ValidAadhaar(n) {
		t.Fatal("valid checksum rejected")
	}
	bad := n[:11] + string('0'+(n[11]-'0'+1)%10)
	if ValidAadhaar(bad) {
		t.Fatal("wrong check digit accepted")
	}
	if ValidAadhaar("1" + n[1:]) {
		t.Fatal("Aadhaar cannot start with 0 or 1")
	}
}

func TestLuhn(t *testing.T) {
	if !Luhn("4111111111111111") || Luhn("4111111111111112") {
		t.Fatal("luhn wrong")
	}
}

func TestDetectAndRedact(t *testing.T) {
	a := aadhaarLike("23412341234")
	spaced := a[:4] + " " + a[4:8] + " " + a[8:]
	text := "Aadhaar " + spaced + ", PAN ABCPE1234F, call 9876543210, mail ravi.k@example.com, OTP is 482913, card 4111 1111 1111 1111"
	out, fs := Redact(text)
	kinds := map[Kind]bool{}
	for _, f := range fs {
		kinds[f.Kind] = true
	}
	for _, k := range []Kind{Aadhaar, PAN, Phone, Email, OTP, Card} {
		if !kinds[k] {
			t.Errorf("missing %s in %v", k, fs)
		}
	}
	for _, secret := range []string{spaced, "ABCPE1234F", "9876543210", "ravi.k@", "482913", "4111 1111 1111 1111"} {
		if strings.Contains(out, secret) {
			t.Errorf("%q not redacted: %s", secret, out)
		}
	}
	if !strings.Contains(out, "XXXXXXXX"+a[8:]) {
		t.Errorf("aadhaar should keep last 4 digits: %s", out)
	}
}

func TestNoFalseAadhaarOnRandomNumber(t *testing.T) {
	a := aadhaarLike("23412341234")
	bad := a[:11] + string('0'+(a[11]-'0'+1)%10)
	for _, f := range Detect("Invoice " + bad) {
		if f.Kind == Aadhaar {
			t.Fatal("checksum-invalid number flagged as Aadhaar")
		}
	}
}
