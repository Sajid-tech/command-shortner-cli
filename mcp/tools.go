package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/placeholder"
)

func (s *Server) tools() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_commands",
			"description": "List the commands the developer has approved for AI agents in this project, with descriptions and the values each one needs.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false},
		},
		{
			"name":        "run_command",
			"description": "Run one approved command by name and return its output and exit code. Only names returned by list_commands are allowed.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name":   map[string]any{"type": "string", "description": "Command name from list_commands"},
					"args":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Extra arguments added to the end of the command"},
					"values": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Values for the command's {{placeholders}}"},
				},
				"required":             []string{"name"},
				"additionalProperties": false,
			},
		},
	}
}

type listed struct {
	Name    string   `json:"name"`
	Desc    string   `json:"description,omitempty"`
	Command string   `json:"command"`
	Values  []string `json:"values,omitempty"`
}

func (s *Server) allowedTargets() []listed {
	allowed := s.Runner.WS.AgentAllowed()
	var out []listed
	for _, name := range config.SortedKeys(allowed) {
		t, err := s.Runner.Resolve(name)
		if err != nil {
			continue
		}
		l := listed{Name: name}
		switch t.Kind {
		case engine.KindAlias:
			l.Desc = t.Alias.Desc
			l.Command = t.Alias.Summary()
			for _, v := range placeholder.Vars(t.Alias.Run.Current()) {
				l.Values = append(l.Values, v.Name)
			}
		case engine.KindTask:
			l.Desc = t.Task.Desc
			l.Command = t.Task.Command
		}
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Server) call(ctx context.Context, name string, raw json.RawMessage) map[string]any {
	switch name {
	case "list_commands":
		list := s.allowedTargets()
		if len(list) == 0 {
			return textResult("No commands are approved for AI agents yet. The developer can approve one with \"agent: true\" on an alias, or list names under \"mcp: allow:\" in .boost.yaml.", false)
		}
		data, _ := json.MarshalIndent(list, "", "  ")
		return textResult(string(data), false)
	case "run_command":
		var args struct {
			Name   string            `json:"name"`
			Args   []string          `json:"args"`
			Values map[string]string `json:"values"`
		}
		if err := json.Unmarshal(raw, &args); err != nil || args.Name == "" {
			return textResult("run_command needs a \"name\"", true)
		}
		if !s.Runner.WS.AgentAllowed()[args.Name] {
			return textResult(fmt.Sprintf("%q is not approved for AI agents. Call list_commands to see what is allowed.", args.Name), true)
		}
		t, err := s.Runner.Resolve(args.Name)
		if err != nil {
			return textResult(err.Error(), true)
		}
		ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		buf, req := engine.Capture()
		req.NoPrompt = true
		req.Silent = true
		req.Quiet = true
		req.Values = args.Values
		req.Extra = args.Args
		res, err := s.Runner.Run(ctx, t, req)
		output := buf.String()
		if len(output) > maxOutput {
			output = "…(earlier output cut)…\n" + output[len(output)-maxOutput:]
		}
		if err != nil {
			return textResult(fmt.Sprintf("Could not run %s: %v\n%s", args.Name, err, output), true)
		}
		return textResult(fmt.Sprintf("exit code: %d\n\n%s", res.ExitCode, output), res.ExitCode != 0)
	}
	return textResult("unknown tool: "+name, true)
}
