//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func replaceFile(source, target string) error { return os.Rename(source, target) }
func configureConsole(*exec.Cmd)              {}
func consoleStreams() (stdin, stdout, stderr *os.File) {
	return os.Stdin, os.Stdout, os.Stderr
}
