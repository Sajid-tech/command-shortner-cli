package gistsync

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/secrets"
)

const FileName = "boost-config.yaml"

type Gist struct {
	ID        string    `json:"id"`
	UpdatedAt time.Time `json:"updated_at"`
	HTMLURL   string    `json:"html_url"`
	Files     map[string]struct {
		Content   string `json:"content"`
		Truncated bool   `json:"truncated"`
		RawURL    string `json:"raw_url"`
	} `json:"files"`
}

type Client struct {
	token string
	http  *http.Client
	base  string
}

func NewClientWithToken(token, base string) *Client {
	if base == "" {
		base = "https://api.github.com"
	}
	return &Client{token: token, http: &http.Client{Timeout: 20 * time.Second}, base: base}
}

func NewClient() (*Client, error) {
	token := os.Getenv("BOOST_GITHUB_TOKEN")
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	if token == "" {
		if v, err := secrets.Get("GITHUB_TOKEN"); err == nil {
			token = v
		}
	}
	if token == "" {
		return nil, fmt.Errorf("sync needs a GitHub token with the \"gist\" permission.\n  1. Create one at https://github.com/settings/tokens/new?scopes=gist&description=boost\n  2. Save it with: boost secret set GITHUB_TOKEN")
	}
	return NewClientWithToken(token, os.Getenv("BOOST_GITHUB_API")), nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var r io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "boost-cli")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	switch {
	case resp.StatusCode == 401:
		return fmt.Errorf("GitHub rejected the token (check that it is valid and has the \"gist\" permission)")
	case resp.StatusCode == 404:
		return fmt.Errorf("gist not found (it may be deleted, or the token cannot see it)")
	case resp.StatusCode >= 300:
		return fmt.Errorf("GitHub API error %d: %s", resp.StatusCode, string(data))
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

func (c *Client) Get(ctx context.Context, id string) (*Gist, string, error) {
	var g Gist
	if err := c.do(ctx, http.MethodGet, "/gists/"+id, nil, &g); err != nil {
		return nil, "", err
	}
	f, ok := g.Files[FileName]
	if !ok {
		return &g, "", nil
	}
	content := f.Content
	if f.Truncated && f.RawURL != "" {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, f.RawURL, nil)
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, "", err
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		content = string(data)
	}
	return &g, content, nil
}

func (c *Client) Create(ctx context.Context, content string) (*Gist, error) {
	body := map[string]any{
		"description": "boost CLI aliases (synced by boost)",
		"public":      false,
		"files":       map[string]any{FileName: map[string]string{"content": content}},
	}
	var g Gist
	if err := c.do(ctx, http.MethodPost, "/gists", body, &g); err != nil {
		return nil, err
	}
	return &g, nil
}

func (c *Client) Update(ctx context.Context, id, content string) (*Gist, error) {
	body := map[string]any{"files": map[string]any{FileName: map[string]string{"content": content}}}
	var g Gist
	if err := c.do(ctx, http.MethodPatch, "/gists/"+id, body, &g); err != nil {
		return nil, err
	}
	return &g, nil
}
