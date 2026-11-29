package ai

import (
	"fmt"
	"runtime"
	"strings"
)

func systemPrompt(shell string) string {
	return fmt.Sprintf("You help a developer in their terminal. Their OS is %s and their shell is %s. "+
		"Be accurate and brief. Prefer standard, widely available tools. Never invent flags.", runtime.GOOS, shell)
}

func askPrompt(question string) string {
	return "Give me one shell command for this task: " + question
}

func explainPrompt(command string) string {
	return "Explain what this shell command does, step by step, in plain English. Use short bullet points and mention anything risky.\n\n" + command
}

func fixPrompt(command string, exitCode int, output string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "This command failed with exit code %d:\n\n%s\n", exitCode, command)
	if output != "" {
		fmt.Fprintf(&b, "\nLast part of its output:\n\n%s\n", output)
	} else {
		b.WriteString("\nThe output was not saved.\n")
	}
	b.WriteString("\nExplain the most likely reason in one or two sentences, then give the fixed command (or the command to run first) on its own line starting with \"$ \". Keep it short.")
	return b.String()
}

var askSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"command":     map[string]any{"type": "string", "description": "A single shell command that does what was asked"},
		"explanation": map[string]any{"type": "string", "description": "One or two plain-English sentences explaining the command"},
		"dangerous":   map[string]any{"type": "boolean", "description": "True if the command deletes data, changes system settings or is hard to undo"},
	},
	"required":             []string{"command", "explanation", "dangerous"},
	"additionalProperties": false,
}
