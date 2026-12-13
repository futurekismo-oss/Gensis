package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func copyTemplate(srcRoot, dstRoot, projectName string) {
	err := filepath.WalkDir(srcRoot, func(srcPath string, d fs.DirEntry, walkErr error) error {
		must(walkErr)

		name := d.Name()
		if name == preInitScriptName || name == postInitScriptName {
			return nil
		}

		relPath, err := filepath.Rel(srcRoot, srcPath)
		must(err)

		dstPath := filepath.Join(dstRoot, relPath)

		if d.IsDir() {
			err := os.MkdirAll(dstPath, 0o755)
			must(err)
			return nil
		}

		info, err := d.Info()
		must(err)

		copyFile(srcPath, dstPath, projectName, info.Mode().Perm())
		return nil
	})
	must(err)
}

func copyFile(srcPath, dstPath, projectName string, mode os.FileMode) {
	data, err := os.ReadFile(srcPath)
	must(err)

	if isBinary(data) {
		err := os.WriteFile(dstPath, data, mode)
		must(err)
		return
	}

	rendered := strings.ReplaceAll(string(data), projectNameToken, projectName)
	err = os.WriteFile(dstPath, []byte(rendered), mode)
	must(err)

	fmt.Printf(" - Copy: %s to %s\n", srcPath, dstPath)
}

func isBinary(data []byte) bool {
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}

	if bytes.IndexByte(sample, 0) != -1 {
		return true
	}

	return !utf8.Valid(sample)
}

func runScript(scriptPath, workDir, projectName string) {
	info, err := os.Stat(scriptPath)
	if os.IsNotExist(err) {
		println("%s does not exist", info)
		return
	}
	must(err)

	if info.IsDir() {
		println("%s is a directory", info)
		return
	}

	ensureExecutable(scriptPath, info.Mode().Perm())

	cmd := exec.Command(scriptPath)
	cmd.Dir = workDir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(
		os.Environ(),
		"GENSIS_PROJECT_NAME="+projectName,
		"GENSIS_OUT_DIR="+workDir,
	)

	err = cmd.Run()
	must(err)
}

func ensureExecutable(scriptPath string, mode os.FileMode) {
	if mode&0o111 != 0 {
		return
	}

	err := os.Chmod(scriptPath, mode|0o755)
	must(err)
}
