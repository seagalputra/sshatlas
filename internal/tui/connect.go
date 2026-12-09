package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/seagalputra/sshatlas/internal/ssh"
)

type sshFinishedMsg struct {
	alias string
	err   error
}

func connectCmd(configPath, alias string) tea.Cmd {
	cmd := ssh.Command(configPath, alias)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return sshFinishedMsg{
			alias: alias,
			err:   err,
		}
	})
}
