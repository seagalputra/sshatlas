package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/seagalputra/sshatlas/internal/ssh"
)

type writeResultMsg struct {
	op        string
	alias     string
	nextAlias string
	err       error
}

func (m *Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if key == "ctrl+c" {
		return m, tea.Quit
	}

	if m.showHelp {
		return m.handleHelpKey(key)
	}

	if m.popup != nil {
		return m.handlePopupKey(msg)
	}

	// While the filter input is active every key belongs to the list.
	if m.list.FilterState() == list.Filtering {
		return m.updateList(msg)
	}

	return m.handleListKey(msg)
}

func (m *Model) handleHelpKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "?", "q":
		m.showHelp = false
	}
	return m, nil
}

func (m *Model) handleListKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit

	case "enter":
		return m, m.connect()

	case "a":
		return m, m.openAdd()

	case "e":
		return m, m.openEdit()

	case "x":
		m.openDelete()
		return m, nil

	case "d":
		m.openDetail()
		return m, nil

	case "r":
		m.reload(m.selectedAlias())
		return m, nil

	case "?":
		m.showHelp = true
		return m, nil

	case "esc":
		if m.list.FilterState() != list.Unfiltered {
			m.list.ResetFilter()
		}
		return m, nil
	}

	return m.updateList(msg)
}

func (m *Model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) handlePopupKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := m.popup
	if p == nil || p.busy {
		return m, nil
	}

	switch p.kind {
	case popupAddDSN:
		return m.handleAddDSNKey(msg)
	case popupAddAlias:
		return m.handleAddAliasKey(msg)
	case popupEdit:
		return m.handleEditKey(msg)
	case popupDelete:
		return m.handleDeleteKey(msg)
	case popupDetail:
		return m.handleDetailKey(msg)
	}
	return m, nil
}

func (m *Model) handleAddDSNKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := m.popup
	switch msg.String() {
	case "esc":
		m.popup = nil
		return m, nil
	case "enter":
		if _, err := parseDSN(p.dsn.Value()); err != nil {
			p.err = err.Error()
			return m, nil
		}
		p.err = ""
		p.kind = popupAddAlias
		p.dsn.Blur()
		return m, p.alias.Focus()
	}

	var cmd tea.Cmd
	p.dsn, cmd = p.dsn.Update(msg)
	return m, cmd
}

func (m *Model) handleAddAliasKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := m.popup
	switch msg.String() {
	case "esc":
		m.popup = nil
		return m, nil
	case "enter":
		return m, m.submitAdd()
	}

	var cmd tea.Cmd
	p.alias, cmd = p.alias.Update(msg)
	return m, cmd
}

func (m *Model) handleEditKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := m.popup
	switch msg.String() {
	case "esc":
		m.popup = nil
		return m, nil
	case "tab", "shift+tab":
		return m, m.toggleEditFocus()
	case "enter":
		return m, m.submitEdit()
	}

	var cmd tea.Cmd
	if p.focus == 0 {
		p.dsn, cmd = p.dsn.Update(msg)
	} else {
		p.alias, cmd = p.alias.Update(msg)
	}
	return m, cmd
}

func (m *Model) handleDeleteKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := m.popup
	switch msg.String() {
	case "y":
		p.busy = true
		return m, m.deleteCmd(p.host.Alias, p.nextAlias)
	case "n", "esc":
		m.popup = nil
	}
	return m, nil
}

func (m *Model) handleDetailKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := m.popup
	switch msg.String() {
	case "d", "esc":
		m.popup = nil
	case "enter":
		return m, m.connectHost(p.host)
	case "j", "down":
		if p.off < m.detailMaxOffset() {
			p.off++
		}
	case "k", "up":
		if p.off > 0 {
			p.off--
		}
	case "g", "home":
		p.off = 0
	case "G", "end":
		p.off = m.detailMaxOffset()
	}
	return m, nil
}

func (m *Model) toggleEditFocus() tea.Cmd {
	p := m.popup
	if p.focus == 0 {
		p.dsn.Blur()
		p.focus = 1
		return p.alias.Focus()
	}
	p.alias.Blur()
	p.focus = 0
	return p.dsn.Focus()
}

func (m *Model) updatePopupMsg(msg tea.Msg) tea.Cmd {
	p := m.popup
	if p == nil {
		return nil
	}

	var cmd tea.Cmd
	switch p.kind {
	case popupAddDSN:
		p.dsn, cmd = p.dsn.Update(msg)
	case popupAddAlias:
		p.alias, cmd = p.alias.Update(msg)
	case popupEdit:
		p.dsn, _ = p.dsn.Update(msg)
		p.alias, cmd = p.alias.Update(msg)
	}
	return cmd
}

func (m *Model) submitAdd() tea.Cmd {
	p := m.popup
	target, err := parseDSN(p.dsn.Value())
	if err != nil {
		p.err = err.Error()
		return nil
	}

	alias := strings.TrimSpace(p.alias.Value())
	if alias == "" {
		alias = autoAlias(target.Host, target.Port, m.hostAliases())
	}
	in := ssh.HostInput{
		Alias:    alias,
		HostName: target.Host,
		User:     target.User,
		Port:     target.Port,
	}
	if err := in.Validate(); err != nil {
		p.err = err.Error()
		return nil
	}

	p.err = ""
	p.busy = true
	return m.saveCmd(in, "")
}

func (m *Model) submitEdit() tea.Cmd {
	p := m.popup
	target, err := parseDSN(p.dsn.Value())
	if err != nil {
		p.err = err.Error()
		return nil
	}

	alias := strings.TrimSpace(p.alias.Value())
	if alias == "" {
		p.err = "alias is required"
		return nil
	}
	in := ssh.HostInput{
		Alias:    alias,
		HostName: target.Host,
		User:     target.User,
		Port:     target.Port,
	}
	if err := in.Validate(); err != nil {
		p.err = err.Error()
		return nil
	}

	p.err = ""
	p.busy = true
	return m.saveCmd(in, p.host.Alias)
}

func (m *Model) saveCmd(in ssh.HostInput, oldAlias string) tea.Cmd {
	store := m.store
	op := "added"
	if oldAlias != "" {
		op = "saved"
	}
	return func() tea.Msg {
		var err error
		if oldAlias == "" {
			err = store.Create(in)
		} else {
			err = store.Update(oldAlias, in)
		}
		return writeResultMsg{
			op:    op,
			alias: in.Alias,
			err:   err,
		}
	}
}

func (m *Model) deleteCmd(alias, nextAlias string) tea.Cmd {
	store := m.store
	return func() tea.Msg {
		return writeResultMsg{
			op:        "deleted",
			alias:     alias,
			nextAlias: nextAlias,
			err:       store.Delete(alias),
		}
	}
}

func (m *Model) handleWriteResult(msg writeResultMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		if m.popup != nil && m.popup.acceptsWriteError() {
			m.popup.err = msg.err.Error()
			m.popup.busy = false
			return m, nil
		}
		m.popup = nil
		m.status = msg.err.Error()
		m.isError = true
		return m, nil
	}

	selectAlias := msg.alias
	if msg.op == "deleted" {
		selectAlias = msg.nextAlias
	}
	m.popup = nil
	m.reload(selectAlias)
	if !m.isError {
		m.status = fmt.Sprintf("%s %s", msg.op, msg.alias)
	}
	return m, nil
}
