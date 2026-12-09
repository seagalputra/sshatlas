package tui

import (
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/seagalputra/sshatlas/internal/ssh"
)

// View implements tea.Model.
func (m *Model) View() tea.View {
	if m.width < 40 || m.height < 10 {
		v := tea.NewView(dimStyle.Render("terminal too small — need at least 40x10"))
		v.AltScreen = true
		return v
	}

	var body string
	if m.showHelp {
		body = m.helpView()
	} else {
		body = m.listView()
	}

	page := pageStyle.Render(body)
	if m.popup != nil && !m.showHelp {
		page = m.overlay(page, m.popupView())
	}

	v := tea.NewView(page)
	v.AltScreen = true
	v.WindowTitle = "sshatlas"
	return v
}

func (m *Model) contentWidth() int {
	return max(m.width-2*pagePadX, 1)
}

func (m *Model) contentHeight() int {
	return max(m.height-pagePadTop-pagePadBottom, 1)
}

func (m *Model) listView() string {
	return m.headerView() + "\n\n" + m.list.View() + "\n\n" + m.footerView()
}

func (m *Model) headerView() string {
	hosts, warnings := 0, 0
	if m.cfg != nil {
		hosts = len(m.cfg.Hosts)
		warnings = len(m.cfg.Warnings)
	}

	// Every segment carries the panel background because the color resets at
	// the end of each styled segment would otherwise punch holes in it.
	onHeader := func(s lipgloss.Style) lipgloss.Style {
		return s.Background(headerBgColor)
	}

	line := onHeader(titleStyle).Render("sshatlas") +
		onHeader(dimStyle).Render("  |  "+ssh.ShortenPath(m.cfgPath)) +
		onHeader(dimStyle).Render(fmt.Sprintf("  |  %d hosts", hosts))
	if warnings > 0 {
		line += onHeader(warnStyle).Render(fmt.Sprintf("  |  %d warnings", warnings))
	}
	if m.status != "" {
		style := onHeader(dimStyle)
		if m.isError {
			style = onHeader(errorStyle)
		}
		line += style.Render("  |  " + m.status)
	}

	width := m.contentWidth()
	line = fitLine(line, max(width-4, 1))
	return headerStyle.Width(width).Render(line)
}

func (m *Model) footerView() string {
	keys := listKeys
	if m.showHelp {
		keys = helpKeys
	} else if m.popup != nil {
		keys = m.popup.keys()
	}

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, keyStyle.Render(k.key)+dimStyle.Render(" "+k.desc))
	}
	line := fitLine(strings.Join(parts, dimStyle.Render("  |  ")), m.contentWidth())

	return line
}

func (m *Model) helpView() string {
	lines := []string{
		titleStyle.Render("keys"),
		"",
	}
	for _, k := range []keyHelp{
		{
			key:  "enter",
			desc: "connect to the selected host",
		},
		{
			key:  "a",
			desc: "add a host",
		},
		{
			key:  "e",
			desc: "edit the selected host",
		},
		{
			key:  "x",
			desc: "delete the selected host",
		},
		{
			key:  "d",
			desc: "show every option in a popup",
		},
		{
			key:  "/",
			desc: "filter hosts (alias, host, user, port)",
		},
		{
			key:  "esc",
			desc: "clear filter / close panel",
		},
		{
			key:  "r",
			desc: "reload the config from disk",
		},
		{
			key:  "j/k",
			desc: "move / scroll",
		},
		{
			key:  "g/G",
			desc: "jump to top / bottom",
		},
		{
			key:  "?",
			desc: "toggle this help",
		},
		{
			key:  "q",
			desc: "quit",
		},
	} {
		lines = append(lines, keyStyle.Render(fmt.Sprintf("%-8s", k.key))+dimStyle.Render(k.desc))
	}

	if m.cfg != nil && len(m.cfg.Warnings) > 0 {
		lines = append(lines, "", warnStyle.Render(fmt.Sprintf("warnings (%d)", len(m.cfg.Warnings))))
		for _, w := range m.cfg.Warnings {
			lines = append(lines, warnStyle.Render("  • "+warningText(w)))
		}
	}

	bodyH := m.listHeight()
	if len(lines) > bodyH {
		lines = lines[:bodyH]
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}
	for i, line := range lines {
		lines[i] = fitLine(line, m.contentWidth())
	}

	return m.headerView() + "\n\n" + strings.Join(lines, "\n") + "\n\n" + m.footerView()
}

func warningText(err error) string {
	w, ok := errors.AsType[*ssh.Warning](err)
	if ok && w.Path != "" {
		return ssh.ShortenPath(w.Path) + ": " + w.Message
	}
	return err.Error()
}

func fitLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return lipgloss.NewStyle().MaxWidth(width).MaxHeight(1).Render(s)
}
