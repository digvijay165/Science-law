package govlegal

import (
	"strings"
	"testing"

	"legalease/backend/internal/models"
)

func tpl() *models.LegalTemplate {
	return &models.LegalTemplate{
		Slug:   "t",
		Fields: `[{"name":"name","required":true,"maxLen":20},{"name":"place","required":false}]`,
		BodyEn: "I, {{.name}}, at {{.place}}.",
		BodyHi: "मैं, {{.name}}, {{.place}} में।",
	}
}

func TestRenderDraftWatermark(t *testing.T) {
	out, probs, err := RenderDraft(tpl(), "en", map[string]string{"name": "Sita", "place": "Ajmer"})
	if err != nil || probs != nil {
		t.Fatal(err, probs)
	}
	if !strings.Contains(out, "I, Sita, at Ajmer.") || strings.Count(out, "NOT A LEGALLY VALID") != 2 {
		t.Fatalf("bad output:\n%s", out)
	}
	hi, _, _ := RenderDraft(tpl(), "hi", map[string]string{"name": "सीता"})
	if !strings.Contains(hi, "मसौदा") {
		t.Fatal("Hindi watermark missing")
	}
}

func TestRenderDraftValidation(t *testing.T) {
	_, p, _ := RenderDraft(tpl(), "en", map[string]string{})
	if p["name"] != "required" {
		t.Fatalf("missing required field not reported: %v", p)
	}
	_, p, _ = RenderDraft(tpl(), "en", map[string]string{"name": "{{.place}}"})
	if p["name"] == "" {
		t.Fatal("template syntax in input not blocked")
	}
	_, p, _ = RenderDraft(tpl(), "en", map[string]string{"name": "A", "evil": "x"})
	if p["evil"] != "unknown field" {
		t.Fatal("unknown field accepted")
	}
	_, p, _ = RenderDraft(tpl(), "en", map[string]string{"name": strings.Repeat("क", 21)})
	if p["name"] == "" {
		t.Fatal("max length not enforced (runes)")
	}
}
