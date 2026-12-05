package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"legalease/backend/internal/security"
)

// Config mirrors the AI_* environment variables.
type Config struct {
	Provider      string // noop | ollama | gemini | openai_compat
	Model         string
	BaseURL       string
	APIKey        string
	AllowExternal bool

	// Speech-to-text: "none" or "whisper" (any OpenAI-compatible /v1/audio/transcriptions server,
	// e.g. a local faster-whisper / whisper.cpp server).
	STTProvider string
	STTBaseURL  string
	STTModel    string
	STTAPIKey   string

	// Text-to-speech: "none" or "piper" (Piper HTTP server). The browser's own speech
	// synthesis is used by the frontend when this is "none".
	TTSProvider string
	TTSBaseURL  string
	TTSVoiceEn  string
	TTSVoiceHi  string
}

// NewFromConfig builds the Service. Unset parts stay Noop, which reports "not configured".
func NewFromConfig(c Config) (*Service, error) {
	s := &Service{Text: &Noop{}, STT: &Noop{}, TTS: &Noop{}, AllowExternal: c.AllowExternal}
	switch c.Provider {
	case "", "noop":
	case "ollama":
		p, err := NewOllama(orDefault(c.BaseURL, "http://127.0.0.1:11434"), orDefault(c.Model, "llama3.2:3b"))
		if err != nil {
			return nil, err
		}
		s.Text = p
	case "gemini":
		if c.APIKey == "" {
			return nil, fmt.Errorf("AI_PROVIDER=gemini needs AI_API_KEY (free key from Google AI Studio)")
		}
		s.Text = NewGemini(c.APIKey, orDefault(c.Model, "gemini-2.5-flash"))
	case "openai_compat":
		if c.BaseURL == "" || c.Model == "" {
			return nil, fmt.Errorf("AI_PROVIDER=openai_compat needs AI_BASE_URL and AI_MODEL")
		}
		p, err := NewOpenAICompat(c.BaseURL, c.APIKey, c.Model)
		if err != nil {
			return nil, err
		}
		s.Text = p
	default:
		return nil, fmt.Errorf("unknown AI provider %q", c.Provider)
	}
	switch c.STTProvider {
	case "", "none":
	case "whisper":
		w, err := NewWhisper(c.STTBaseURL, c.STTAPIKey, orDefault(c.STTModel, "whisper-1"))
		if err != nil {
			return nil, err
		}
		s.STT = w
	default:
		return nil, fmt.Errorf("unknown speech-to-text provider %q", c.STTProvider)
	}
	switch c.TTSProvider {
	case "", "none":
	case "piper":
		p, err := NewPiper(c.TTSBaseURL, c.TTSVoiceEn, c.TTSVoiceHi)
		if err != nil {
			return nil, err
		}
		s.TTS = p
	default:
		return nil, fmt.Errorf("unknown text-to-speech provider %q", c.TTSProvider)
	}
	return s, nil
}

// ───────────── Ollama (local) ─────────────

// Ollama calls a local Ollama server: POST /api/generate. Data stays on this machine
// when the base URL is localhost. https://github.com/ollama/ollama/blob/main/docs/api.md
type Ollama struct {
	base   string
	model  string
	local  bool
	client *http.Client
}

func NewOllama(base, model string) (*Ollama, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid AI_BASE_URL %q", base)
	}
	local := isLoopbackHost(u.Hostname())
	return &Ollama{base: strings.TrimRight(base, "/"), model: model, local: local,
		// Operator-configured endpoint: private addresses allowed, but only this host.
		client: security.NewSafeHTTPClient(security.SafeClientOptions{Timeout: 120 * time.Second, AllowPrivate: true, AllowedHosts: []string{u.Hostname()}})}, nil
}

func (o *Ollama) Name() string  { return "ollama:" + o.model }
func (o *Ollama) IsLocal() bool { return o.local }

func (o *Ollama) Generate(ctx context.Context, req TextRequest) (TextResponse, error) {
	body := map[string]any{"model": o.model, "system": req.System, "prompt": req.Prompt, "stream": false,
		"options": map[string]any{"temperature": req.Temperature}}
	if req.MaxTokens > 0 {
		body["options"].(map[string]any)["num_predict"] = req.MaxTokens
	}
	if req.JSON {
		body["format"] = "json"
	}
	var out struct {
		Response string `json:"response"`
		Error    string `json:"error"`
	}
	if err := postJSON(ctx, o.client, o.base+"/api/generate", nil, body, &out); err != nil {
		return TextResponse{}, err
	}
	if out.Error != "" {
		return TextResponse{}, fmt.Errorf("ollama: %s", out.Error)
	}
	return TextResponse{Text: strings.TrimSpace(out.Response), Provider: "ollama", Model: o.model}, nil
}

// ───────────── Gemini (external, needs API key) ─────────────

// Gemini calls the Gemini API generateContent endpoint. NEEDS AI_API_KEY and AI_ALLOW_EXTERNAL=true.
// https://ai.google.dev/api/generate-content
type Gemini struct {
	key    string
	model  string
	client *http.Client
}

func NewGemini(key, model string) *Gemini {
	return &Gemini{key: key, model: model, client: security.NewSafeHTTPClient(security.SafeClientOptions{
		Timeout: 60 * time.Second, AllowedHosts: []string{"generativelanguage.googleapis.com"}})}
}

func (g *Gemini) Name() string  { return "gemini:" + g.model }
func (g *Gemini) IsLocal() bool { return false }

func (g *Gemini) Generate(ctx context.Context, req TextRequest) (TextResponse, error) {
	gen := map[string]any{"temperature": req.Temperature}
	if req.MaxTokens > 0 {
		gen["maxOutputTokens"] = req.MaxTokens
	}
	if req.JSON {
		gen["responseMimeType"] = "application/json"
	}
	body := map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": req.System}}},
		"contents":          []map[string]any{{"role": "user", "parts": []map[string]string{{"text": req.Prompt}}}},
		"generationConfig":  gen,
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/" + url.PathEscape(g.model) + ":generateContent"
	// The key goes in a header, not the URL, so it never appears in proxy or access logs.
	if err := postJSON(ctx, g.client, endpoint, map[string]string{"x-goog-api-key": g.key}, body, &out); err != nil {
		return TextResponse{}, err
	}
	var sb strings.Builder
	for _, c := range out.Candidates {
		for _, p := range c.Content.Parts {
			sb.WriteString(p.Text)
		}
		break
	}
	if sb.Len() == 0 {
		return TextResponse{}, fmt.Errorf("gemini returned no text (possibly blocked by safety filters)")
	}
	return TextResponse{Text: strings.TrimSpace(sb.String()), Provider: "gemini", Model: g.model}, nil
}

// ───────────── OpenAI-compatible (Groq, OpenRouter, OmniRoute, LM Studio, vLLM ...) ─────────────

// OpenAICompat calls POST {base}/chat/completions. Works with any server that implements the
// OpenAI Chat Completions format. Local servers (LM Studio, OmniRoute on localhost) count as local.
type OpenAICompat struct {
	base   string
	key    string
	model  string
	local  bool
	client *http.Client
}

func NewOpenAICompat(base, key, model string) (*OpenAICompat, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid AI_BASE_URL %q", base)
	}
	local := isLoopbackHost(u.Hostname())
	return &OpenAICompat{base: strings.TrimRight(base, "/"), key: key, model: model, local: local,
		client: security.NewSafeHTTPClient(security.SafeClientOptions{Timeout: 120 * time.Second, AllowPrivate: local, AllowedHosts: []string{u.Hostname()}})}, nil
}

func (o *OpenAICompat) Name() string { return "openai_compat:" + o.model }

// IsLocal is true only for a loopback base URL. Note: a local gateway such as OmniRoute may itself
// forward to cloud providers; treat it as external in that case by setting a non-loopback URL.
func (o *OpenAICompat) IsLocal() bool { return o.local }

func (o *OpenAICompat) Generate(ctx context.Context, req TextRequest) (TextResponse, error) {
	body := map[string]any{"model": o.model, "temperature": req.Temperature, "messages": []map[string]string{
		{"role": "system", "content": req.System}, {"role": "user", "content": req.Prompt}}}
	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}
	if req.JSON {
		body["response_format"] = map[string]string{"type": "json_object"}
	}
	headers := map[string]string{}
	if o.key != "" {
		headers["Authorization"] = "Bearer " + o.key
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := postJSON(ctx, o.client, o.base+"/chat/completions", headers, body, &out); err != nil {
		return TextResponse{}, err
	}
	if len(out.Choices) == 0 {
		return TextResponse{}, fmt.Errorf("provider returned no choices")
	}
	return TextResponse{Text: strings.TrimSpace(out.Choices[0].Message.Content), Provider: "openai_compat", Model: o.model}, nil
}

// ───────────── helpers ─────────────

func postJSON(ctx context.Context, client *http.Client, endpoint string, headers map[string]string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("AI request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		// Never echo the request (it may contain the key); a short slice of the reply is enough.
		msg := string(raw)
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return fmt.Errorf("AI provider returned HTTP %d: %s", resp.StatusCode, msg)
	}
	return json.Unmarshal(raw, out)
}

func isLoopbackHost(h string) bool {
	h = strings.ToLower(h)
	return h == "localhost" || h == "127.0.0.1" || h == "::1" || strings.HasSuffix(h, ".localhost")
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}
