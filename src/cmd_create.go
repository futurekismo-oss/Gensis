package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/subchen/go-cli/v3"
)

type createOpts struct {
	name   string
	outDir string
}

func createCmd() *cli.Command {
	opts := &createOpts{}

	flags := []*cli.Flag{
		{
			Name:     "n, name",
			Usage:    "Name of project",
			DefValue: "test",
			Value:    &opts.name,
		},
		{
			Name:     "o, out",
			Usage:    "Output directory",
			DefValue: ".",
			Value:    &opts.outDir,
		},
	}

	return &cli.Command{
		Name:   "create",
		Usage:  "Create a project based on a template",
		Flags:  flags,
		Action: func(ctx *cli.Context) { runCreate(ctx, opts) },
	}
}

func runCreate(ctx *cli.Context, opts *createOpts) {
	args := ctx.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "template name is required")
		os.Exit(1)
	}

	templateName := args[0]

	projectName := defaultIfEmpty(opts.name, defaultProjectName)
	outputDir := canonicalDir(defaultIfEmpty(opts.outDir, currentDir()))

	templateDir := filepath.Join(templateBaseDir(), templateName)
	_, err := os.Stat(templateDir)
	if err != nil {
		fmt.Printf("Template '%s' not found in %s\n", templateName, templateBaseDir())
		os.Exit(1)
	}

	err = os.MkdirAll(outputDir, 0o755)
	must(err)

	fmt.Println("Template:", templateDir)
	fmt.Println("Output Dir:", outputDir)
	fmt.Println("Project Name:", projectName)


	preInitScript := filepath.Join(templateDir, preInitScriptName) 
	runScript(preInitScript, outputDir, projectName)

	copyTemplate(templateDir, outputDir, projectName)

	postInitScript := filepath.Join(templateDir, postInitScriptName) 
	runScript(postInitScript, outputDir, projectName)

}
