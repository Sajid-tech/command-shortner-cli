package ai

import "context"

const maxFixOutput = 6000

func TailOutput(output string) string {
	if len(output) > maxFixOutput {
		return output[len(output)-maxFixOutput:]
	}
	return output
}

func (c *Client) Fix(ctx context.Context, command string, exitCode int, output string) (string, error) {
	return c.complete(ctx, fixPrompt(command, exitCode, TailOutput(output)), nil)
}
