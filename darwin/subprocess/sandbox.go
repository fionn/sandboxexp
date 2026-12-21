//go:build darwin

package sandboxSubprocess

import (
	"fmt"
	"os"
	"os/exec"
)

// IsSandboxed checks if we're running inside a sandbox.
func IsSandboxed() bool {
	return os.Getenv("sandboxed") != ""
}

// Exec executes the currently running binary in a sandboxed environment.
// Recommended usage is something like
//
//	if !IsSandboxed() {
//	    return Exec(profile)
//	}
//
//	businessLogic()
//
// in order to exit once the subprocess completes.
func Exec(profile string) error {
	if IsSandboxed() {
		return fmt.Errorf("failed to execute sandboxed subprocess: process is already sandboxed")
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get path to current executable: %w", err)
	}

	args := []string{"-p", profile, executable}
	args = append(args, os.Args[1:]...)

	cmd := exec.Command("/usr/bin/sandbox-exec", args...)
	cmd.Env = append(os.Environ(), "sandboxed=1")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("error while executing subprocess: %w", err)
	}

	return nil
}
