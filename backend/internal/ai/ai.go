// Package ai defines provider-independent interfaces for text generation, speech-to-text and
// text-to-speech, plus a Service that enforces the privacy rules before any provider is called.
//
// Adding a provider = one new file implementing TextProvider (or SpeechToText / TextToSpeech)
// and one case in NewFromConfig. No handler or module code changes.
package ai

import (
	"context"
	"errors"
	"strings"
	"sync"

	"legalease/backend/internal/platform/pii"
)

var (
	ErrNotConfigured      = errors.New("AI provider is not configured")
	ErrExternalNotAllowed = errors.New("sending text to an external AI provider is disabled (set AI_ALLOW_EXTERNAL=true to allow masked text)")
)

type TextRequest struct {
	System      string  // instructions; never contains user data
	Prompt      string  // user content; masked by Service before it reaches a provider
	MaxTokens   int     // 0 = provider default
	Temperature float64 // 0..1
	JSON        bool    // ask the model for a JSON object where supported
}

type TextResponse struct {
	Text     string `json:"text"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// TextProvider is implemented by every text model adapter.
type TextProvider interface {
	Name() string
	// IsLocal reports whether data stays on this machine (e.g. Ollama on localhost).
	IsLocal() bool
	Generate(ctx context.Context, req TextRequest) (TextResponse, error)
}

type Transcript struct {
	Text     string `json:"text"`
	Language string `json:"language"`
}

// SpeechToText converts recorded audio (e.g. audio/webm from the browser) to text.
// Planned adapters: whisper.cpp server (local), Gemini audio input, Bhashini (needs government access).
type SpeechToText interface {
	Name() string
	IsLocal() bool
	Transcribe(ctx context.Context, audio []byte, mime, lang string) (Transcript, error)
}

type Audio struct {
	Data []byte `json:"-"`
	MIME string `json:"mime"`
}

// TextToSpeech turns text into audio. Planned adapters: Piper (local), browser speechSynthesis
// on the frontend, Bhashini (needs government access).
type TextToSpeech interface {
	Name() string
	IsLocal() bool
	Synthesize(ctx context.Context, text, lang string) (Audio, error)
}

// Service is what modules use. It applies, in order:
//  1. PII masking of the prompt (Aadhaar, PAN, phone, account numbers, OTPs ...), always;
//  2. a hard stop for non-local providers unless AI_ALLOW_EXTERNAL=true;
//  3. a safety system prompt that forbids legal guarantees and notarisation claims.
type Service struct {
	Text          TextProvider
	STT           SpeechToText
	TTS           TextToSpeech
	AllowExternal bool

	mu sync.RWMutex // guards the fields above once the service is shared (admins can swap providers at runtime)
}

// SafetyPreamble is prepended to every system prompt.
const SafetyPreamble = `You are LegalEase AI, an assistant for Indian citizens. Rules you must follow:
- You give general information, not legal advice. Suggest a lawyer or the District Legal Services Authority (DLSA) for specific cases.
- Never say a document is legally valid. Drafts become valid only after proper signing, stamping and notarisation or attestation by an authorised person.
- Never claim you can notarise anything or that a stamp paper is genuine.
- Never guarantee eligibility for a scheme; the issuing department decides.
- Masked values like XXXXXXXX1234 or [OTP] are intentional; never ask for the full value.
- Reply in the user's language (Hindi or English).`

func (s *Service) snapshot() (TextProvider, SpeechToText, TextToSpeech, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Text, s.STT, s.TTS, s.AllowExternal
}

// Replace swaps in the providers of next (used when an admin saves new AI settings).
func (s *Service) Replace(next *Service) {
	t, st, tt, ext := next.snapshot()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Text, s.STT, s.TTS, s.AllowExternal = t, st, tt, ext
}

func isReal(p interface{ Name() string }) bool {
	if p == nil {
		return false
	}
	_, isNoop := p.(*Noop)
	return !isNoop
}

func (s *Service) Available() bool {
	t, _, _, _ := s.snapshot()
	return isReal(t)
}

// ProviderStatus is safe to show to any user: it never contains keys or URLs.
type ProviderStatus struct {
	Available bool   `json:"available"`
	Provider  string `json:"provider"`
	Local     bool   `json:"local"`
	// NeedsConsent is true when using it sends (masked) data off this machine.
	NeedsConsent bool `json:"needsConsent"`
	// Blocked is true when the provider is external but AI_ALLOW_EXTERNAL is off.
	Blocked bool `json:"blocked"`
}

type Status struct {
	Text          ProviderStatus `json:"text"`
	STT           ProviderStatus `json:"speechToText"`
	TTS           ProviderStatus `json:"textToSpeech"`
	AllowExternal bool           `json:"allowExternal"`
}

func statusOf(p interface {
	Name() string
	IsLocal() bool
}, allowExt bool) ProviderStatus {
	if p == nil {
		return ProviderStatus{Provider: "none", Local: true}
	}
	st := ProviderStatus{Available: isReal(p), Provider: p.Name(), Local: p.IsLocal()}
	if st.Available && !st.Local {
		st.NeedsConsent = true
		st.Blocked = !allowExt
		st.Available = allowExt
	}
	return st
}

func (s *Service) Status() Status {
	t, st, tt, ext := s.snapshot()
	return Status{Text: statusOf(t, ext), STT: statusOf(st, ext), TTS: statusOf(tt, ext), AllowExternal: ext}
}

// Transcribe applies the same external-provider rule to audio.
func (s *Service) Transcribe(ctx context.Context, audio []byte, mime, lang string) (Transcript, error) {
	_, st, _, ext := s.snapshot()
	if !isReal(st) {
		return Transcript{}, ErrNotConfigured
	}
	if !st.IsLocal() && !ext {
		return Transcript{}, ErrExternalNotAllowed
	}
	return st.Transcribe(ctx, audio, mime, lang)
}

// Synthesize turns text into audio. The text is masked first: spoken output never reads out IDs.
func (s *Service) Synthesize(ctx context.Context, text, lang string) (Audio, error) {
	_, _, tt, ext := s.snapshot()
	if !isReal(tt) {
		return Audio{}, ErrNotConfigured
	}
	if !tt.IsLocal() && !ext {
		return Audio{}, ErrExternalNotAllowed
	}
	masked, _ := pii.Redact(text)
	return tt.Synthesize(ctx, masked, lang)
}

// Generate masks the prompt, checks the external-provider rule and calls the provider.
// It returns the PII kinds that were masked so callers can tell the user.
func (s *Service) Generate(ctx context.Context, req TextRequest) (TextResponse, []pii.Kind, error) {
	tp, _, _, allowExt := s.snapshot()
	if tp == nil {
		return TextResponse{}, nil, ErrNotConfigured
	}
	if !tp.IsLocal() && !allowExt {
		return TextResponse{}, nil, ErrExternalNotAllowed
	}
	masked, findings := pii.Redact(req.Prompt)
	req.Prompt = masked
	req.System = SafetyPreamble + "\n\n" + strings.TrimSpace(req.System)
	kinds := make([]pii.Kind, 0, len(findings))
	for _, f := range findings {
		kinds = append(kinds, f.Kind)
	}
	resp, err := tp.Generate(ctx, req)
	return resp, kinds, err
}

// Noop is the default provider: it makes no network calls and always says it is not configured.
type Noop struct{}

func (*Noop) Name() string  { return "none" }
func (*Noop) IsLocal() bool { return true }
func (*Noop) Generate(context.Context, TextRequest) (TextResponse, error) {
	return TextResponse{}, ErrNotConfigured
}
func (*Noop) Transcribe(context.Context, []byte, string, string) (Transcript, error) {
	return Transcript{}, ErrNotConfigured
}
func (*Noop) Synthesize(context.Context, string, string) (Audio, error) {
	return Audio{}, ErrNotConfigured
}
