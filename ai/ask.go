package ai

import (
	"context"
	"encoding/json"
	"fmt"
)

type Suggestion struct {
	Command     string `json:"command"`
	Explanation string `json:"explanation"`
	Dangerous   bool   `json:"dangerous"`
}

func (c *Client) Ask(ctx context.Context, question string) (Suggestion, error) {
	text, err := c.complete(ctx, askPrompt(question), askSchema)
	if err != nil {
		return Suggestion{}, err
	}
	var s Suggestion
	if err := json.Unmarshal([]byte(text), &s); err != nil || s.Command == "" {
		return Suggestion{}, fmt.Errorf("unexpected answer from Gemini: %s", text)
	}
	return s, nil
}
