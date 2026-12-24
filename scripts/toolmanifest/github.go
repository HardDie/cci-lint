package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	apiURL      = "https://api.github.com/repos/"
	downloadURL = "https://github.com/"
)

type release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

type asset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"` // "sha256:<hex>"
}

type github struct {
	client *http.Client
	token  string // optional, raises the rate limit of the API
}

// releases returns every release of a repo.
func (g *github) releases(ctx context.Context, repo string) ([]release, error) {
	var all []release

	for page := 1; ; page++ {
		var rs []release
		if err := g.api(ctx, fmt.Sprintf("%s/releases?per_page=100&page=%d", repo, page), &rs); err != nil {
			return nil, err
		}

		if len(rs) == 0 {
			return all, nil
		}

		all = append(all, rs...)
	}
}

// provenance returns the sigstore bundles that attest how the file with this digest was built.
func (g *github) provenance(ctx context.Context, repo, digest string) ([]json.RawMessage, error) {
	var res struct {
		Attestations []struct {
			Bundle json.RawMessage `json:"bundle"`
		} `json:"attestations"`
	}
	if err := g.api(ctx, repo+"/attestations/"+digest+"?predicate_type=provenance", &res); err != nil {
		return nil, err
	}

	bundles := make([]json.RawMessage, 0, len(res.Attestations))
	for _, a := range res.Attestations {
		bundles = append(bundles, a.Bundle)
	}

	return bundles, nil
}

func (g *github) api(ctx context.Context, path string, v any) error {
	body, err := g.get(ctx, apiURL+path, g.token)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("GET %s: %w", apiURL+path, err)
	}

	return nil
}

func (g *github) get(ctx context.Context, url, token string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden, http.StatusTooManyRequests:
		return nil, fmt.Errorf("GET %s: %s (rate limit? set GITHUB_TOKEN)", url, resp.Status)
	default:
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}

	return body, nil
}

// assetURL is where a release asset is downloaded from.
func assetURL(repo, tag, name string) string {
	return downloadURL + repo + "/releases/download/" + tag + "/" + name
}

// attestFunc checks that bundles prove that data was built by a workflow of repo.
type attestFunc func(ctx context.Context, repo string, data []byte, bundles []json.RawMessage) error

// ghAttest verifies with the GitHub CLI. Given the bundles, gh needs no token.
func ghAttest(gh string) attestFunc {
	return func(ctx context.Context, repo string, data []byte, bundles []json.RawMessage) error {
		dir, err := os.MkdirTemp("", "toolmanifest")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)

		file := filepath.Join(dir, sumsName)
		if err := os.WriteFile(file, data, 0o600); err != nil {
			return err
		}

		var lines []byte
		for _, b := range bundles {
			lines = append(append(lines, b...), '\n')
		}

		bundle := filepath.Join(dir, "bundles.jsonl") // gh goes by the extension
		if err := os.WriteFile(bundle, lines, 0o600); err != nil {
			return err
		}

		out, err := exec.CommandContext(ctx, gh, "attestation", "verify", file, "--repo", repo, "--bundle", bundle).CombinedOutput()
		if err != nil {
			return fmt.Errorf("gh attestation verify: %w\n%s", err, out)
		}

		return nil
	}
}
