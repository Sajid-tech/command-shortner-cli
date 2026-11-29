package ai

import "context"

func (c *Client) Explain(ctx context.Context, command string) (string, error) {
	return c.complete(ctx, explainPrompt(command), nil)
}
