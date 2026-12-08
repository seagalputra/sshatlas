package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type sshFinishedMsg struct {
	alias string
	err   error
}

func connectCmd(configPath, alias string) tea.Cmd {
	args := []string{"-F", configPath}
	if strings.HasPrefix(alias, "-") {
		args = append(args, "--")
	}
	args = append(args, alias)

	// #nosec G204 -- ssh is a fixed binary, exec.Command does not use a
	// shell, and an alias starting with "-" is placed after "--" so ssh
	// cannot parse it as an option.
	cmd := exec.Command("ssh", args...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return sshFinishedMsg{
			alias: alias,
			err:   err,
		}
	})
}

func describeSSHResult(m sshFinishedMsg) (string, bool) {
	if m.err == nil {
		return fmt.Sprintf("disconnected from %s", m.alias), false
	}

	execErr, ok := errors.AsType[*exec.Error](m.err)
	if ok && errors.Is(execErr.Err, exec.ErrNotFound) {
		return "ssh binary not found in PATH", true
	}

	if exitErr, ok := errors.AsType[*exec.ExitError](m.err); ok {
		return fmt.Sprintf("ssh %s: %s", m.alias, exitErr.String()), true
	}

	return fmt.Sprintf("ssh %s: %v", m.alias, m.err), true
}
