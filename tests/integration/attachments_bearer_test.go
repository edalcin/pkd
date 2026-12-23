package integration_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"testing"
)

var attachmentURLRe = regexp.MustCompile(`/api/attachments/\d+`)

// attachmentRequest calls path with the given Authorization header ("" = none).
func attachmentRequest(t *testing.T, method, path, auth string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, body
}

// The agent token downloads files of Notas and Memórias, but not of Documentos,
// and it never deletes. The route is reachable from the internet without
// Cloudflare Access, so the refusals matter as much as the download.
func TestGetAttachment_Bearer(t *testing.T) {
	const token = "Bearer test-import-token"
	png, err := base64.StdEncoding.DecodeString(tiny1x1PNGBase64)
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}

	create := func(path, title string, extra map[string]interface{}) string {
		t.Helper()
		body := map[string]interface{}{
			"title":   title,
			"content": "<p>corpo</p>",
			"attachments": []map[string]interface{}{
				{"filename": "foto.png", "mime_type": "image/png", "data_base64": tiny1x1PNGBase64},
			},
		}
		for k, v := range extra {
			body[k] = v
		}
		resp := noteBearerRequest(t, http.MethodPost, path, body)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create %s: want 201, got %d", path, resp.StatusCode)
		}
		var doc struct {
			BodyHTML string `json:"body_html"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
			t.Fatalf("decode: %v", err)
		}
		url := attachmentURLRe.FindString(doc.BodyHTML)
		if url == "" {
			t.Fatalf("no attachment URL in body: %s", doc.BodyHTML)
		}
		return url
	}

	note := create("/api/notes", "Nota com anexo para o agente", nil)
	memory := create("/api/memories", "Memória com anexo para o agente", map[string]interface{}{
		"date": map[string]interface{}{"year": 2026},
	})
	document := create("/api/documents", "Documento com anexo fora do alcance do agente", nil)

	for name, url := range map[string]string{"nota": note, "memória": memory} {
		code, body := attachmentRequest(t, http.MethodGet, url, token)
		if code != http.StatusOK || !bytes.Equal(body, png) {
			t.Errorf("%s with token: want 200 and the original bytes, got %d (%d bytes)", name, code, len(body))
		}
	}

	refusals := []struct {
		name, method, url, auth string
		want                    int
	}{
		{"documento with token", http.MethodGet, document, token, http.StatusNotFound},
		{"wrong token", http.MethodGet, note, "Bearer wrong", http.StatusUnauthorized},
		{"no credentials", http.MethodGet, note, "", http.StatusUnauthorized},
		{"delete with token", http.MethodDelete, note, token, http.StatusUnauthorized},
	}
	for _, tc := range refusals {
		if code, _ := attachmentRequest(t, tc.method, tc.url, tc.auth); code != tc.want {
			t.Errorf("%s: want %d, got %d", tc.name, tc.want, code)
		}
	}

	// The UI session still downloads files of every type.
	resp := apiGet(t, loginClient(t), document)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("documento with session: want 200, got %d", resp.StatusCode)
	}
}
