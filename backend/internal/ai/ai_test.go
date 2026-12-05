package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type spy struct {
	local bool
	got   TextRequest
}

func (s *spy) Name() string  { return "spy" }
func (s *spy) IsLocal() bool { return s.local }
func (s *spy) Generate(_ context.Context, r TextRequest) (TextResponse, error) {
	s.got = r
	return TextResponse{Text: "ok", Provider: "spy"}, nil
}

func TestExternalProviderBlockedByDefault(t *testing.T) {
	p := &spy{local: false}
	_, _, err := (&Service{Text: p}).Generate(context.Background(), TextRequest{Prompt: "hi"})
	if !errors.Is(err, ErrExternalNotAllowed) || p.got.Prompt != "" {
		t.Fatalf("external call not blocked: %v", err)
	}
}

func TestPromptMaskedBeforeProvider(t *testing.T) {
	p := &spy{local: false}
	s := &Service{Text: p, AllowExternal: true}
	_, kinds, err := s.Generate(context.Background(), TextRequest{Prompt: "My PAN is ABCPE1234F and phone 9876543210"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(p.got.Prompt, "ABCPE1234F") || strings.Contains(p.got.Prompt, "9876543210") {
		t.Fatalf("raw PII reached provider: %q", p.got.Prompt)
	}
	if len(kinds) < 2 || !strings.HasPrefix(p.got.System, SafetyPreamble) {
		t.Fatalf("kinds %v / preamble missing", kinds)
	}
}

func TestReplaceAndStatus(t *testing.T) {
	s := &Service{Text: &Noop{}, STT: &Noop{}, TTS: &Noop{}}
	if s.Available() || s.Status().Text.Available {
		t.Fatal("noop reported available")
	}
	s.Replace(&Service{Text: &spy{local: true}, STT: &Noop{}, TTS: &Noop{}})
	st := s.Status()
	if !st.Text.Available || st.Text.NeedsConsent || st.STT.Available {
		t.Fatalf("status after replace: %+v", st)
	}
	s.Replace(&Service{Text: &spy{local: false}, STT: &Noop{}, TTS: &Noop{}, AllowExternal: false})
	if st := s.Status().Text; st.Available || !st.Blocked || !st.NeedsConsent {
		t.Fatalf("external blocked status: %+v", st)
	}
}
