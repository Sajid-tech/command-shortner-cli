package packs

import "github.com/Sajid-tech/command-shortner-cli/domain"

var npmPack = Pack{
	Name: "npm",
	Desc: "Node.js / npm shortcuts",
	Aliases: map[string]*domain.Alias{
		"ni":     a("npm install", "Install dependencies"),
		"nid":    a("npm install -D {{package}}", "Add a dev dependency"),
		"nd":     a("npm run dev", "Start the dev server"),
		"nb":     a("npm run build", "Build the project"),
		"nt":     a("npm test", "Run tests"),
		"nout":   a("npm outdated", "Show outdated packages"),
		"nclean": a("rm -rf node_modules package-lock.json && npm install", "Reinstall everything from scratch"),
	},
}
