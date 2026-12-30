package store

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// DefaultChatModel is used until the administrator picks another model.
const DefaultChatModel = "models/gemini-helium"

// chatModelMinInput is the smallest context window offered. The chat sends
// whole documents (ADR-006 D2), and the general-purpose Gemini models all have
// 1M tokens; the specialised ones (omni, robotics, image) have far less.
const chatModelMinInput = 1_000_000

// chatModelRe matches "models/gemini-4[.<minor>]-<variant>[-preview]" and
// "models/gemini-helium", which Google named without the version number: only the
// Gemini 4 family is offered, by the owner's choice (ADR-006 D9). Aliases
// (-latest), dated snapshots and specialised builds (-tts, -image,
// -customtools) do not match. The ID is spliced into the request URL, so the
// anchors are also what keeps a stored value from altering the path.
var chatModelRe = regexp.MustCompile(`^models/gemini-(?:4(?:\.(\d+))?-([a-z]+(?:-lite)?)(-preview)?|helium)$`)

const (
	// undocumentedHelium is listed by the API next to DefaultChatModel but is
	// absent from Google's documentation, so it is never used.
	undocumentedHelium = "models/gemini-4-helium"
	// retiredArgon has been rerouted by Google to gemini-4-carbon since
	// 2026-12-15. It is no longer offered, but a saved choice keeps working.
	retiredArgon = "models/gemini-4-argon"
)

// ChatModelInfo is one model offered in the administration screen.
type ChatModelInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// IsValidChatModel reports whether m has the shape of a chat model ID. It does
// not tell whether the API still serves it: only ListChatModels knows that.
func IsValidChatModel(m string) bool {
	return m != undocumentedHelium && chatModelRe.MatchString(m)
}

// ListChatModels asks the Gemini API which models apiKey can use and returns
// the newest version of each Gemini 4 chat variant (hydrogen, carbon, ...),
// the default first, then newest first. See ADR-006 D9.
func ListChatModels(ctx context.Context, apiKey string) ([]ChatModelInfo, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("gemini models: missing apiKey")
	}
	// 1000 is the API's maximum page size, far above the current catalogue.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, geminiBaseURL+"models?pageSize=1000", nil)
	if err != nil {
		return nil, err
	}
	setGeminiAuth(req, apiKey)
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("gemini models: status %d: %s", resp.StatusCode, snippet)
	}
	var out struct {
		Models []struct {
			Name             string   `json:"name"`
			DisplayName      string   `json:"displayName"`
			InputTokenLimit  int      `json:"inputTokenLimit"`
			Thinking         bool     `json:"thinking"`
			SupportedMethods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("gemini models: decode: %w", err)
	}

	type candidate struct {
		ChatModelInfo
		minor   int
		preview bool
	}
	// newestFirst orders by version; at the same version, stable beats preview.
	newestFirst := func(a, b candidate) int {
		if c := cmp.Compare(b.minor, a.minor); c != 0 {
			return c
		}
		if a.preview != b.preview {
			if b.preview {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	}

	newest := map[string]candidate{}
	for _, m := range out.Models {
		parts := chatModelRe.FindStringSubmatch(m.Name)
		if parts == nil || m.Name == undocumentedHelium || m.Name == retiredArgon || !m.Thinking || m.InputTokenLimit < chatModelMinInput ||
			!slices.Contains(m.SupportedMethods, "generateContent") {
			continue
		}
		c := candidate{ChatModelInfo: ChatModelInfo{ID: m.Name, Label: m.DisplayName}, preview: parts[3] != ""}
		c.minor, _ = strconv.Atoi(parts[1]) // empty when absent: stays 0
		variant := parts[2]
		if m.Name == DefaultChatModel {
			variant = "helium"
		}
		if c.Label == "" {
			c.Label = strings.TrimPrefix(m.Name, "models/")
		}
		if cur, ok := newest[variant]; !ok || newestFirst(c, cur) < 0 {
			newest[variant] = c
		}
	}
	sorted := make([]candidate, 0, len(newest))
	for _, c := range newest {
		sorted = append(sorted, c)
	}
	slices.SortFunc(sorted, func(a, b candidate) int {
		if (a.ID == DefaultChatModel) != (b.ID == DefaultChatModel) {
			if a.ID == DefaultChatModel {
				return -1
			}
			return 1
		}
		return newestFirst(a, b)
	})
	models := make([]ChatModelInfo, len(sorted))
	for i, c := range sorted {
		models[i] = c.ChatModelInfo
	}
	return models, nil
}
