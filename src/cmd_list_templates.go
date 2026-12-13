package main

import (
	"fmt"
	"os"

	"github.com/subchen/go-cli/v3"
)

func ListTemplatesCmd() *cli.Command {
	return &cli.Command{
		Name:   "list-templates",
		Usage:  "List all the templates avaliable in ~/.config/gensis",
		Action: listTemplates,
	}
}

func listTemplates(ctx *cli.Context) {
	template_dir := templateBaseDir()

	entries, err := os.ReadDir(template_dir)
	must(err)

	found := false
	for _, entry := range entries {
		if entry.IsDir() {
			found = true
			println("Avaliable Templates: ")
			fmt.Printf(" - %s\n", entry.Name())
		}
	}

	if !found {
		fmt.Printf("No Templates found in '%s'\n", template_dir)
	}
}
