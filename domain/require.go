package domain

type Require struct {
	Branch   string     `yaml:"branch,omitempty"`
	CleanGit bool       `yaml:"clean_git,omitempty"`
	Tools    StringList `yaml:"tools,omitempty"`
	Files    StringList `yaml:"files,omitempty"`
	Env      StringList `yaml:"env,omitempty"`
}

func (r *Require) IsZero() bool {
	return r == nil || (r.Branch == "" && !r.CleanGit && len(r.Tools) == 0 && len(r.Files) == 0 && len(r.Env) == 0)
}

func (r *Require) Describe() []string {
	if r.IsZero() {
		return nil
	}
	var parts []string
	if r.Branch != "" {
		parts = append(parts, "branch "+r.Branch)
	}
	if r.CleanGit {
		parts = append(parts, "clean git")
	}
	for _, t := range r.Tools {
		parts = append(parts, "tool "+t)
	}
	for _, f := range r.Files {
		parts = append(parts, "file "+f)
	}
	for _, e := range r.Env {
		parts = append(parts, "$"+e)
	}
	return parts
}
