package packs

import "github.com/Sajid-tech/command-shortner-cli/domain"

var gitPack = Pack{
	Name: "git",
	Desc: "Everyday git shortcuts",
	Aliases: map[string]*domain.Alias{
		"gs":    a("git status -sb", "Short git status"),
		"ga":    a("git add -A", "Stage all changes"),
		"gc":    a(`git commit -m "{{message}}"`, "Commit with a message"),
		"gca":   a("git commit --amend --no-edit", "Add staged changes to the last commit"),
		"gp":    a("git push", "Push current branch"),
		"gpl":   a("git pull --rebase", "Pull with rebase"),
		"gl":    a("git log --oneline --graph --decorate -20", "Pretty log of the last 20 commits"),
		"gco":   a("git checkout {{branch: git branch --format='%(refname:short)'}}", "Pick a branch to switch to"),
		"gnb":   a("git checkout -b {{name}}", "Create a new branch"),
		"gd":    a("git diff", "Show unstaged changes"),
		"gds":   a("git diff --staged", "Show staged changes"),
		"gst":   a("git stash push -u", "Stash everything"),
		"gsp":   a("git stash pop", "Bring back the last stash"),
		"gundo": a("git reset --soft HEAD~1", "Undo the last commit, keep the changes"),
	},
}
