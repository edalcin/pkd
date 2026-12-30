package unit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/edalcin/pkd/internal/store"
)

// TestSettingsStore_ChatModel covers the three branches of the Chat model
// lookup that ADR-006 D9 and ADR-004 D7 pin down: absent key falls back to the
// compiled default, a chat model ID round-trips, and a persisted value that is
// not a chat model ID falls back WITHOUT being
// rewritten in the DB (silently overwriting the administrator's setting is
// worse than ignoring it).
func TestSettingsStore_ChatModel(t *testing.T) {
	db, err := store.Open("file:store_chat_model_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	settings := store.NewSettingsStore(db)

	got, err := settings.ChatModel()
	if err != nil {
		t.Fatalf("ChatModel on empty store: %v", err)
	}
	if got != store.DefaultChatModel {
		t.Errorf("absent key: got %q, want default %q", got, store.DefaultChatModel)
	}

	const carbon = "models/gemini-4-carbon"
	if err := settings.SetChatModel(carbon); err != nil {
		t.Fatalf("SetChatModel: %v", err)
	}
	if got, _ := settings.ChatModel(); got != carbon {
		t.Errorf("round-trip: got %q, want %q", got, carbon)
	}

	// The ID is spliced into the Gemini URL, so a value that could alter the
	// path must never come back from the lookup.
	const stale = "models/gemini-4-carbon/../../files"
	if err := settings.Set("chat.model", stale); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if got, _ := settings.ChatModel(); got != store.DefaultChatModel {
		t.Errorf("stale model: got %q, want default %q", got, store.DefaultChatModel)
	}
	if raw, _ := settings.Get("chat.model"); raw != stale {
		t.Errorf("fallback must not rewrite the stored value, got %q", raw)
	}

	if store.IsValidChatModel(stale) {
		t.Error("IsValidChatModel accepted a path")
	}
	if !store.IsValidChatModel(store.DefaultChatModel) {
		t.Error("IsValidChatModel rejected the default model")
	}
	if store.IsValidChatModel("models/gemini-4-helium") {
		t.Error("IsValidChatModel accepted the undocumented Helium ID")
	}
	if store.IsValidChatModel("models/gemini-3.8-flash") {
		t.Error("IsValidChatModel accepted a model outside the Gemini 4 family")
	}
}

// TestListChatModels feeds the shapes the real catalogue contains (2026-12-30)
// and checks that only the newest Gemini 4 text models are offered.
func TestListChatModels(t *testing.T) {
	const catalogue = `{"models":[
	{"name":"models/gemini-3.8-flash","displayName":"Gemini 3.8 Flash","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-3.1-pro-preview","displayName":"Gemini 3.1 Pro Preview","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-carbon","displayName":"Gemini 4 Carbon","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4.2-hydrogen","displayName":"Gemini 4.2 Hydrogen","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4.10-hydrogen","displayName":"Gemini 4.10 Hydrogen","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-neon-preview","displayName":"Neon Preview","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-neon","displayName":"Gemini 4 Neon","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4.1-pro-preview","displayName":"Gemini 4.1 Pro Preview","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4.1-pro-preview-customtools","displayName":"Custom Tools","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-helium","displayName":"Gemini Helium","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-helium","displayName":"Undocumented Helium","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-argon","displayName":"Gemini 4 Argon","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-40-argon","displayName":"Gemini 40 Argon","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-flash-latest","displayName":"Gemini Flash Latest","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-tts","displayName":"TTS","inputTokenLimit":8192,"thinking":false,"supportedGenerationMethods":["generateContent"]},
	{"name":"models/gemini-4-live","displayName":"Live","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["bidiGenerateContent"]},
	{"name":"models/lyria-4","displayName":"Lyria 4","inputTokenLimit":1048576,"thinking":true,"supportedGenerationMethods":["generateContent"]}
	]}`
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1beta/models" || r.Header.Get("x-goog-api-key") != "secret-key" {
			t.Errorf("unexpected request: path %q, key header %q", r.URL.Path, r.Header.Get("x-goog-api-key"))
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(catalogue))
	}))
	defer srv.Close()
	defer store.SetGeminiBaseURLForTest(srv.URL + "/v1beta/")()

	got, err := store.ListChatModels(context.Background(), "secret-key")
	if err != nil {
		t.Fatalf("ListChatModels: %v", err)
	}
	want := []store.ChatModelInfo{
		{ID: "models/gemini-helium", Label: "Gemini Helium"},
		{ID: "models/gemini-4.10-hydrogen", Label: "Gemini 4.10 Hydrogen"},
		{ID: "models/gemini-4.1-pro-preview", Label: "Gemini 4.1 Pro Preview"},
		{ID: "models/gemini-4-carbon", Label: "Gemini 4 Carbon"},
		{ID: "models/gemini-4-neon", Label: "Gemini 4 Neon"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	status = http.StatusForbidden
	if _, err := store.ListChatModels(context.Background(), "secret-key"); err == nil {
		t.Error("an API failure must be reported, not returned as an empty list")
	}
}
