package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	root := flag.String("root", ".", "repository folder")
	out := flag.String("out", "dist/website", "where to write the website")
	flag.Parse()
	files, err := Build(*root, *out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sitegen:", err)
		os.Exit(1)
	}
	fmt.Printf("built %d pages into %s\n", len(files), *out)
}
