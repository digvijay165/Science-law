package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"legalease/backend/internal/security"
)

// ───────────── Whisper (speech-to-text) ─────────────

// Whisper calls any server that implements the OpenAI-compatible endpoint
// POST {base}/audio/transcriptions (multipart: file, model, language).
// Local options (free, audio stays on this machine):
//   - speaches / faster-whisper-server:  base = http://127.0.0.1:8000/v1
//   - whisper.cpp server started with --inference-path /v1/audio/transcriptions --convert
//     (--convert needs ffmpeg, because browsers record WebM/Opus, not WAV)
type Whisper struct {
	base, key, model string
	local            bool
	client           *http.Client
}

func NewWhisper(base, key, model string) (*Whisper, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid speech-to-text base URL %q", base)
	}
	local := isLoopbackHost(u.Hostname())
	return &Whisper{base: strings.TrimRight(base, "/"), key: key, model: model, local: local,
		client: security.NewSafeHTTPClient(security.SafeClientOptions{Timeout: 120 * time.Second, AllowPrivate: local, AllowedHosts: []string{u.Hostname()}})}, nil
}

func (w *Whisper) Name() string  { return "whisper:" + w.model }
func (w *Whisper) IsLocal() bool { return w.local }

func (w *Whisper) Transcribe(ctx context.Context, audio []byte, mime, lang string) (Transcript, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	ext := "webm"
	switch {
	case strings.Contains(mime, "wav"):
		ext = "wav"
	case strings.Contains(mime, "ogg"):
		ext = "ogg"
	case strings.Contains(mime, "mp4"), strings.Contains(mime, "m4a"):
		ext = "m4a"
	}
	fw, err := mw.CreateFormFile("file", "speech."+ext)
	if err != nil {
		return Transcript{}, err
	}
	_, _ = fw.Write(audio)
	_ = mw.WriteField("model", w.model)
	_ = mw.WriteField("response_format", "json")
	if lang == "hi" || lang == "en" {
		_ = mw.WriteField("language", lang)
	}
	_ = mw.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.base+"/audio/transcriptions", &body)
	if err != nil {
		return Transcript{}, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if w.key != "" {
		req.Header.Set("Authorization", "Bearer "+w.key)
	}
	res, err := w.client.Do(req)
	if err != nil {
		return Transcript{}, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return Transcript{}, fmt.Errorf("speech-to-text server returned %d: %s", res.StatusCode, truncate(string(raw), 200))
	}
	var out struct {
		Text     string `json:"text"`
		Language string `json:"language"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return Transcript{}, fmt.Errorf("speech-to-text: unexpected response")
	}
	if out.Language == "" {
		out.Language = lang
	}
	return Transcript{Text: strings.TrimSpace(out.Text), Language: out.Language}, nil
}

// ───────────── Piper (text-to-speech) ─────────────

// Piper calls a Piper HTTP server (piper1-gpl: `python -m piper.http_server -m <voice>`),
// POST {base}/ with JSON {"text": "...", "voice": "..."}; the reply is a WAV file.
// Voices are free downloads (e.g. hi_IN-pratham-medium, en_IN-... / en_US-lessac-medium).
// If the server was started with a single voice, leave the voice names empty.
type Piper struct {
	base             string
	voiceEn, voiceHi string
	local            bool
	client           *http.Client
}

func NewPiper(base, voiceEn, voiceHi string) (*Piper, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid text-to-speech base URL %q", base)
	}
	local := isLoopbackHost(u.Hostname())
	return &Piper{base: strings.TrimRight(base, "/"), voiceEn: voiceEn, voiceHi: voiceHi, local: local,
		client: security.NewSafeHTTPClient(security.SafeClientOptions{Timeout: 60 * time.Second, AllowPrivate: local, AllowedHosts: []string{u.Hostname()}})}, nil
}

func (p *Piper) Name() string  { return "piper" }
func (p *Piper) IsLocal() bool { return p.local }

func (p *Piper) Synthesize(ctx context.Context, text, lang string) (Audio, error) {
	body := map[string]string{"text": text}
	if v := map[string]string{"en": p.voiceEn, "hi": p.voiceHi}[lang]; v != "" {
		body["voice"] = v
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base+"/", bytes.NewReader(b))
	if err != nil {
		return Audio{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := p.client.Do(req)
	if err != nil {
		return Audio{}, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 20<<20))
	if res.StatusCode != http.StatusOK || len(data) < 12 || string(data[:4]) != "RIFF" {
		return Audio{}, fmt.Errorf("text-to-speech server returned %d (expected a WAV file)", res.StatusCode)
	}
	return Audio{Data: data, MIME: "audio/wav"}, nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
