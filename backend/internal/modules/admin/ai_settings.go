package admin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"legalease/backend/internal/ai"
	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
	"legalease/backend/internal/platform/storage"
)

// AI settings can come from environment variables (default) or be changed by an administrator
// in the dashboard. Saved settings live in app_settings under the key "ai". API keys are
// encrypted with the master key, are write-only through the API and never appear in logs,
// audit records or responses.

const aiSettingKey = "ai"

type storedAI struct {
	Provider      string `json:"provider"`
	Model         string `json:"model"`
	BaseURL       string `json:"baseUrl"`
	AllowExternal bool   `json:"allowExternal"`
	STTProvider   string `json:"sttProvider"`
	STTBaseURL    string `json:"sttBaseUrl"`
	STTModel      string `json:"sttModel"`
	TTSProvider   string `json:"ttsProvider"`
	TTSBaseURL    string `json:"ttsBaseUrl"`
	TTSVoiceEn    string `json:"ttsVoiceEn"`
	TTSVoiceHi    string `json:"ttsVoiceHi"`
	APIKeyEnc     string `json:"apiKeyEnc,omitempty"`
	STTAPIKeyEnc  string `json:"sttApiKeyEnc,omitempty"`
}

func loadStored(db *gorm.DB) (*storedAI, error) {
	var s models.AppSetting
	if err := db.First(&s, "key = ?", aiSettingKey).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var out storedAI
	if err := json.Unmarshal([]byte(s.Value), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func decryptKey(store *storage.Store, ctx, enc string) string {
	if enc == "" {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return ""
	}
	pt, err := store.DecryptSmall(ctx, raw)
	if err != nil {
		return ""
	}
	return string(pt)
}

func encryptKey(store *storage.Store, ctx, key string) (string, error) {
	if key == "" {
		return "", nil
	}
	ct, err := store.EncryptSmall(ctx, []byte(key))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ct), nil
}

// EffectiveAIConfig returns the AI configuration to use: saved admin settings if present,
// otherwise the environment. An env API key is used when no key was saved in the dashboard.
func EffectiveAIConfig(db *gorm.DB, store *storage.Store, env ai.Config) (ai.Config, string, error) {
	s, err := loadStored(db)
	if err != nil || s == nil {
		return env, "environment", err
	}
	c := ai.Config{
		Provider: s.Provider, Model: s.Model, BaseURL: s.BaseURL, AllowExternal: s.AllowExternal,
		STTProvider: s.STTProvider, STTBaseURL: s.STTBaseURL, STTModel: s.STTModel,
		TTSProvider: s.TTSProvider, TTSBaseURL: s.TTSBaseURL, TTSVoiceEn: s.TTSVoiceEn, TTSVoiceHi: s.TTSVoiceHi,
		APIKey:    decryptKey(store, "setting:ai.apiKey", s.APIKeyEnc),
		STTAPIKey: decryptKey(store, "setting:ai.sttApiKey", s.STTAPIKeyEnc),
	}
	if c.APIKey == "" {
		c.APIKey = env.APIKey
	}
	if c.STTAPIKey == "" {
		c.STTAPIKey = env.STTAPIKey
	}
	return c, "dashboard", nil
}

type aiSettingsView struct {
	Source       string    `json:"source"` // environment | dashboard
	Settings     storedAI  `json:"settings"`
	APIKeySet    bool      `json:"apiKeySet"`
	STTAPIKeySet bool      `json:"sttApiKeySet"`
	Status       ai.Status `json:"status"`
	ProviderHelp any       `json:"providers"`
}

var providerHelp = []gin.H{
	{"id": "noop", "kind": "text", "local": true, "needsKey": false, "en": "Off. All non-AI features keep working.", "hi": "बंद। बाकी सभी सुविधाएं चलती रहेंगी।"},
	{"id": "ollama", "kind": "text", "local": true, "needsKey": false, "en": "Ollama on this computer (free, private). Base URL http://127.0.0.1:11434", "hi": "इसी कंप्यूटर पर Ollama (मुफ़्त, निजी)।"},
	{"id": "gemini", "kind": "text", "local": false, "needsKey": true, "en": "Google Gemini (cloud). Needs an API key and 'allow external'. Masked text leaves this computer.", "hi": "Google Gemini (क्लाउड)। API key चाहिए। छिपाया गया टेक्स्ट बाहर जाएगा।"},
	{"id": "openai_compat", "kind": "text", "local": false, "needsKey": false, "en": "Any OpenAI-compatible server (LM Studio, llama.cpp, vLLM, free cloud APIs). Local only if the URL is 127.0.0.1/localhost.", "hi": "कोई भी OpenAI-संगत सर्वर। URL localhost हो तभी स्थानीय।"},
	{"id": "whisper", "kind": "speechToText", "local": true, "needsKey": false, "en": "Whisper server with /v1/audio/transcriptions (faster-whisper, whisper.cpp).", "hi": "Whisper सर्वर (आवाज़ से टेक्स्ट)।"},
	{"id": "piper", "kind": "textToSpeech", "local": true, "needsKey": false, "en": "Piper HTTP server (free voices). If off, the browser's own voice is used.", "hi": "Piper सर्वर। बंद होने पर ब्राउज़र की आवाज़ इस्तेमाल होगी।"},
}

func (h *Handler) aiSettings(c *gin.Context) {
	s, err := loadStored(h.DB)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	v := aiSettingsView{Source: "environment", Status: h.AI.Status(), ProviderHelp: providerHelp}
	if s != nil {
		v.Source = "dashboard"
		v.APIKeySet, v.STTAPIKeySet = s.APIKeyEnc != "" || h.EnvAI.APIKey != "", s.STTAPIKeyEnc != "" || h.EnvAI.STTAPIKey != ""
		s.APIKeyEnc, s.STTAPIKeyEnc = "", ""
		v.Settings = *s
	} else {
		e := h.EnvAI
		v.Settings = storedAI{Provider: e.Provider, Model: e.Model, BaseURL: e.BaseURL, AllowExternal: e.AllowExternal,
			STTProvider: orNone(e.STTProvider), STTBaseURL: e.STTBaseURL, STTModel: e.STTModel,
			TTSProvider: orNone(e.TTSProvider), TTSBaseURL: e.TTSBaseURL, TTSVoiceEn: e.TTSVoiceEn, TTSVoiceHi: e.TTSVoiceHi}
		v.APIKeySet, v.STTAPIKeySet = e.APIKey != "", e.STTAPIKey != ""
	}
	httpx.OK(c, http.StatusOK, v)
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

type aiSettingsReq struct {
	Provider      string  `json:"provider" binding:"required,oneof=noop ollama gemini openai_compat"`
	Model         string  `json:"model" binding:"max=100"`
	BaseURL       string  `json:"baseUrl" binding:"omitempty,url,max=300"`
	AllowExternal bool    `json:"allowExternal"`
	APIKey        *string `json:"apiKey" binding:"omitempty,max=400"` // nil = keep, "" = remove
	STTProvider   string  `json:"sttProvider" binding:"required,oneof=none whisper"`
	STTBaseURL    string  `json:"sttBaseUrl" binding:"omitempty,url,max=300"`
	STTModel      string  `json:"sttModel" binding:"max=100"`
	STTAPIKey     *string `json:"sttApiKey" binding:"omitempty,max=400"`
	TTSProvider   string  `json:"ttsProvider" binding:"required,oneof=none piper"`
	TTSBaseURL    string  `json:"ttsBaseUrl" binding:"omitempty,url,max=300"`
	TTSVoiceEn    string  `json:"ttsVoiceEn" binding:"max=100"`
	TTSVoiceHi    string  `json:"ttsVoiceHi" binding:"max=100"`
}

func (h *Handler) saveAISettings(c *gin.Context) {
	var req aiSettingsReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	prev, err := loadStored(h.DB)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	s := storedAI{Provider: req.Provider, Model: strings.TrimSpace(req.Model), BaseURL: strings.TrimSpace(req.BaseURL), AllowExternal: req.AllowExternal,
		STTProvider: req.STTProvider, STTBaseURL: strings.TrimSpace(req.STTBaseURL), STTModel: strings.TrimSpace(req.STTModel),
		TTSProvider: req.TTSProvider, TTSBaseURL: strings.TrimSpace(req.TTSBaseURL), TTSVoiceEn: strings.TrimSpace(req.TTSVoiceEn), TTSVoiceHi: strings.TrimSpace(req.TTSVoiceHi)}
	if prev != nil {
		s.APIKeyEnc, s.STTAPIKeyEnc = prev.APIKeyEnc, prev.STTAPIKeyEnc
	}
	keyChanged := false
	if req.APIKey != nil {
		if s.APIKeyEnc, err = encryptKey(h.Store, "setting:ai.apiKey", strings.TrimSpace(*req.APIKey)); err != nil {
			httpx.Fail(c, err)
			return
		}
		keyChanged = true
	}
	if req.STTAPIKey != nil {
		if s.STTAPIKeyEnc, err = encryptKey(h.Store, "setting:ai.sttApiKey", strings.TrimSpace(*req.STTAPIKey)); err != nil {
			httpx.Fail(c, err)
			return
		}
		keyChanged = true
	}
	raw, _ := json.Marshal(s)
	uid := httpx.UserID(c)

	// Build the new providers inside the transaction: invalid settings are rolled back, nothing is saved.
	var next *ai.Service
	if err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&models.AppSetting{Key: aiSettingKey, Value: string(raw), UpdatedBy: &uid, UpdatedAt: time.Now().UTC()}).Error; err != nil {
			return err
		}
		cfg, _, err := EffectiveAIConfig(tx, h.Store, h.EnvAI)
		if err != nil {
			return err
		}
		n, err := ai.NewFromConfig(cfg)
		if err != nil {
			return httpx.NewError(http.StatusUnprocessableEntity, "invalid_ai_settings", err.Error(), "AI सेटिंग्स मान्य नहीं हैं: "+err.Error())
		}
		next = n
		return nil
	}); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.AI.Replace(next)
	h.Audit.Record(c, "ai.settings.update", "setting", aiSettingKey, map[string]any{
		"provider": s.Provider, "stt": s.STTProvider, "tts": s.TTSProvider, "allowExternal": s.AllowExternal, "keyChanged": keyChanged})
	h.aiSettings(c)
}

// resetAISettings removes dashboard settings and goes back to the environment variables.
func (h *Handler) resetAISettings(c *gin.Context) {
	next, err := ai.NewFromConfig(h.EnvAI)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.DB.Delete(&models.AppSetting{}, "key = ?", aiSettingKey)
	h.AI.Replace(next)
	h.Audit.Record(c, "ai.settings.reset", "setting", aiSettingKey, nil)
	h.aiSettings(c)
}

// testAISettings sends a harmless fixed prompt (no user data) to check the provider answers.
func (h *Handler) testAISettings(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()
	out := gin.H{}
	if h.AI.Available() {
		start := time.Now()
		r, _, err := h.AI.Generate(ctx, ai.TextRequest{System: "Reply with one word.", Prompt: "Say OK.", MaxTokens: 10})
		if err != nil {
			out["text"] = gin.H{"ok": false, "error": err.Error()}
		} else {
			out["text"] = gin.H{"ok": true, "reply": r.Text, "ms": time.Since(start).Milliseconds()}
		}
	} else {
		out["text"] = gin.H{"ok": false, "error": "not configured"}
	}
	if st := h.AI.Status().TTS; st.Available {
		a, err := h.AI.Synthesize(ctx, "Namaste", "hi")
		if err != nil {
			out["textToSpeech"] = gin.H{"ok": false, "error": err.Error()}
		} else {
			out["textToSpeech"] = gin.H{"ok": true, "bytes": len(a.Data)}
		}
	} else {
		out["textToSpeech"] = gin.H{"ok": false, "error": "not configured (the browser voice will be used)"}
	}
	out["speechToText"] = gin.H{"ok": h.AI.Status().STT.Available, "note": "Speech-to-text is tested from the Voice Assistant page with a real recording."}
	httpx.OK(c, http.StatusOK, out)
}
