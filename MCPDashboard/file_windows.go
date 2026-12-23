package main

import (
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"syscall"
)

func replaceFile(source, target string) error {
	src, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(src, dst, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}

func configureConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE}
}

// os/exec gives the helper null-device streams, so its new console must be opened by name.
func consoleStreams() (stdin, stdout, stderr *os.File) {
	in, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		return os.Stdin, os.Stdout, os.Stderr
	}
	out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		_ = in.Close()
		return os.Stdin, os.Stdout, os.Stderr
	}
	return in, out, out
}
