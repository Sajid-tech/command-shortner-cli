package main

import (
	"os"

	"github.com/Sajid-tech/command-shortner-cli/commands/root"
	"github.com/Sajid-tech/command-shortner-cli/version"
)

func main() {
	os.Exit(root.Execute(version.String()))
}
