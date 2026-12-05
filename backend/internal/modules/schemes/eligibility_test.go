package schemes

import "testing"

func ip(n int) *int      { return &n }
func i64(n int64) *int64 { return &n }
func TestFormatINR(t *testing.T) {
	for n, want := range map[int64]string{0: "₹0", 999: "₹999", 1000: "₹1,000", 250000: "₹2,50,000", 12345678: "₹1,23,45,678"} {
		if got := formatINR(n); got != want {
			t.Errorf("%d: %s want %s", n, got, want)
		}
	}
}

func TestEvaluate(t *testing.T) {
	r := Rules{Categories: []string{"sc"}, MaxAnnualIncome: i64(250000), MinAge: ip(16)}
	if e := Evaluate(r, Profile{Category: "sc", AnnualIncome: i64(200000), Age: ip(19)}); e.Status != PotentiallyEligible {
		t.Fatalf("expected potentially eligible: %+v", e)
	}
	if e := Evaluate(r, Profile{Category: "sc", AnnualIncome: i64(300000), Age: ip(19)}); e.Status != NotEligible {
		t.Fatalf("income over limit must fail: %+v", e)
	}
	if e := Evaluate(r, Profile{Category: "sc"}); e.Status != NeedsCheck {
		t.Fatalf("missing info must ask to check: %+v", e)
	}
	// rules with free-text notes can never be fully confirmed automatically
	r.Notes = "must be studying in a recognised institution"
	if e := Evaluate(r, Profile{Category: "sc", AnnualIncome: i64(1), Age: ip(19)}); e.Status == NotEligible {
		t.Fatalf("notes must not cause failure: %+v", e)
	}
}

func TestParseRulesRejectsUnknown(t *testing.T) {
	if _, err := ParseRules(`{"maxIncome": 5}`); err == nil {
		t.Fatal("typo in rule name accepted silently")
	}
	if _, err := ParseRules(`{"maxAnnualIncome": 5}`); err != nil {
		t.Fatal(err)
	}
}
