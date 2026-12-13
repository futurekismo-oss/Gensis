package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/subchen/go-cli/v3"
)

const projectNameToken = "{{project-name}}"
const defaultProjectName = "example"

const preInitScriptName = "pre-init"
const postInitScriptName = "post-init"

func main() {
	app := cli.NewApp()
	app.Name = "gensis"
	app.Version = "0.1.0"
	app.Usage = "A Project Templating CLI"

	app.Description = "The templates go in ~/.config/gensis/templates. See the README for more information"

	app.Commands = []*cli.Command{
		ListTemplatesCmd(),
		createCmd(),
	}

	app.Run(os.Args)
}

func templateBaseDir() string {
	home, err := os.UserHomeDir()
	must(err)

	dir := filepath.Join(home, ".config", "gensis", "templates")
	err = os.MkdirAll(dir, 0o755)
	must(err)

	return dir
}

// Error handling helper
func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Empty string helper
func defaultIfEmpty(val, defaultVal string) string {
	if val == "" {
		return defaultVal
	}
	return val
}

func currentDir() string {
	dir, err := os.Getwd()
	must(err)

	return dir
}

func canonicalDir(path string) string {
	absPath, err := filepath.Abs(path)
	must(err)

	return absPath
}
