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
const DefaultChatModel = "models/gemini-3.8-flash"

// chatModelMinInput is the smallest context window offered. The chat sends
// whole documents (ADR-006 D2), and the general-purpose Gemini models all have
// 1M tokens; the specialised ones (omni, robotics, image) have far less.
const chatModelMinInput = 1_000_000

// chatModelRe matches "models/gemini-<version>-<variant>[-preview]". Aliases
// (-latest), dated snapshots and specialised builds (-tts, -image,
// -customtools) do not match. The ID is spliced into the request URL, so the
// anchors are also what keeps a stored value from altering the path.
var chatModelRe = regexp.MustCompile(`^models/gemini-(\d+)(?:\.(\d+))?-([a-z]+(?:-lite)?)(-preview)?$`)

// ChatModelInfo is one model offered in the administration screen.
type ChatModelInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// IsValidChatModel reports whether m has the shape of a chat model ID. It does
// not tell whether the API still serves it: only ListChatModels knows that.
func IsValidChatModel(m string) bool {
	return chatModelRe.MatchString(m)
}

// ListChatModels asks the Gemini API which models apiKey can use and returns
// the newest version of each chat variant (flash, flash-lite, pro, ...),
// newest first. See ADR-006 D9.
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
		major, minor int
		preview      bool
	}
	// newestFirst orders by version; at the same version, stable beats preview.
	newestFirst := func(a, b candidate) int {
		if c := cmp.Or(cmp.Compare(b.major, a.major), cmp.Compare(b.minor, a.minor)); c != 0 {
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
		if parts == nil || !m.Thinking || m.InputTokenLimit < chatModelMinInput ||
			!slices.Contains(m.SupportedMethods, "generateContent") {
			continue
		}
		c := candidate{ChatModelInfo: ChatModelInfo{ID: m.Name, Label: m.DisplayName}, preview: parts[4] != ""}
		c.major, _ = strconv.Atoi(parts[1])
		c.minor, _ = strconv.Atoi(parts[2]) // empty when absent: stays 0
		if c.Label == "" {
			c.Label = strings.TrimPrefix(m.Name, "models/")
		}
		if cur, ok := newest[parts[3]]; !ok || newestFirst(c, cur) < 0 {
			newest[parts[3]] = c
		}
	}
	sorted := make([]candidate, 0, len(newest))
	for _, c := range newest {
		sorted = append(sorted, c)
	}
	slices.SortFunc(sorted, newestFirst)
	models := make([]ChatModelInfo, len(sorted))
	for i, c := range sorted {
		models[i] = c.ChatModelInfo
	}
	return models, nil
}
