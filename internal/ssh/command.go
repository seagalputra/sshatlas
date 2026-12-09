package ssh

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Command builds the system ssh invocation for alias using configPath.
func Command(configPath, alias string) *exec.Cmd {
	args := []string{"-F", configPath}
	if strings.HasPrefix(alias, "-") {
		args = append(args, "--")
	}
	args = append(args, alias)

	// #nosec G204 -- ssh is a fixed binary, exec.Command does not use a
	// shell, and an alias starting with "-" is placed after "--" so ssh
	// cannot parse it as an option.
	return exec.Command("ssh", args...)
}

// DescribeResult turns the result of an ssh session into a status message and
// whether it failed.
func DescribeResult(alias string, err error) (string, bool) {
	if err == nil {
		return fmt.Sprintf("disconnected from %s", alias), false
	}

	execErr, ok := errors.AsType[*exec.Error](err)
	if ok && errors.Is(execErr.Err, exec.ErrNotFound) {
		return "ssh binary not found in PATH", true
	}

	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return fmt.Sprintf("ssh %s: %s", alias, exitErr.String()), true
	}

	return fmt.Sprintf("ssh %s: %v", alias, err), true
}
