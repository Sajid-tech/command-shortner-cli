package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"google.golang.org/genai"

	"github.com/Sajid-tech/command-shortner-cli/secrets"
)

const (
	DefaultModel = "gemini-3.8-flash"
	KeyName      = "GEMINI_API_KEY"
	keyHelp      = "Get a free key at https://aistudio.google.com/apikey and save it with: boost secret set GEMINI_API_KEY"
)

type Options struct {
	Model   string
	Shell   string
	APIKey  string
	BaseURL string
	Timeout time.Duration
}

type Client struct {
	client *genai.Client
	model  string
	shell  string
}

func APIKey() string {
	for _, name := range []string{"GEMINI_API_KEY", "GOOGLE_API_KEY"} {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	if v, err := secrets.Get(KeyName); err == nil {
		return v
	}
	return ""
}

func New(ctx context.Context, opts Options) (*Client, error) {
	if opts.Model == "" {
		opts.Model = DefaultModel
	}
	if opts.APIKey == "" {
		opts.APIKey = APIKey()
	}
	if opts.APIKey == "" {
		return nil, fmt.Errorf("no Gemini API key found. %s", keyHelp)
	}
	if opts.Timeout == 0 {
		opts.Timeout = 90 * time.Second
	}
	cfg := &genai.ClientConfig{
		APIKey:     opts.APIKey,
		Backend:    genai.BackendGeminiAPI,
		HTTPClient: &http.Client{Timeout: opts.Timeout},
	}
	if opts.BaseURL != "" {
		cfg.HTTPOptions.BaseURL = opts.BaseURL
	}
	c, err := genai.NewClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Client{client: c, model: opts.Model, shell: opts.Shell}, nil
}

func (c *Client) Model() string { return c.model }

func (c *Client) complete(ctx context.Context, prompt string, schema map[string]any) (string, error) {
	cfg := &genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText(systemPrompt(c.shell), genai.RoleUser),
	}
	if schema != nil {
		cfg.ResponseMIMEType = "application/json"
		cfg.ResponseJsonSchema = schema
	}
	resp, err := c.client.Models.GenerateContent(ctx, c.model, genai.Text(prompt), cfg)
	if err != nil {
		return "", friendlyError(err, c.model)
	}
	if resp.PromptFeedback != nil && resp.PromptFeedback.BlockReason != "" {
		return "", fmt.Errorf("Gemini declined to answer this request")
	}
	if len(resp.Candidates) > 0 && resp.Candidates[0].FinishReason == genai.FinishReasonSafety {
		return "", fmt.Errorf("Gemini declined to answer this request")
	}
	text := strings.TrimSpace(resp.Text())
	if text == "" {
		return "", fmt.Errorf("Gemini returned an empty answer")
	}
	return text, nil
}

func friendlyError(err error, model string) error {
	var apiErr genai.APIError
	if !errors.As(err, &apiErr) {
		return err
	}
	switch {
	case apiErr.Code == 401 || apiErr.Code == 403 || (apiErr.Code == 400 && strings.Contains(strings.ToLower(apiErr.Message), "api key")):
		return fmt.Errorf("your Gemini API key was rejected. %s", keyHelp)
	case apiErr.Code == 429:
		return fmt.Errorf("Gemini is rate limiting requests right now, try again in a moment")
	case apiErr.Code == 404:
		return fmt.Errorf("model %q was not found; change it with the ai_model setting", model)
	}
	return fmt.Errorf("Gemini API error (%d): %s", apiErr.Code, apiErr.Message)
}
