package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m *model) View() tea.View {
	if m.width < 40 || m.height < 10 {
		v := tea.NewView(dimStyle.Render("terminal too small — need at least 40x10"))
		v.AltScreen = true
		return v
	}

	var body string
	switch {
	case m.showHelp:
		body = m.helpView()
	case m.showDetail:
		body = m.detailView()
	default:
		body = m.listView()
	}

	v := tea.NewView(body)
	v.AltScreen = true
	v.WindowTitle = "sshm"
	return v
}

func (m *model) listView() string {
	return m.headerView() + "\n\n" + m.list.View() + "\n\n" + m.footerView()
}

func (m *model) headerView() string {
	hosts, included, warnings := 0, 0, 0
	if m.cfg != nil {
		hosts = len(m.cfg.Hosts)
		warnings = len(m.cfg.Warnings)
		for _, h := range m.cfg.Hosts {
			if h.Included {
				included++
			}
		}
	}

	line1 := titleStyle.Render("sshm") + dimStyle.Render("  ·  "+shortPath(m.cfgPath))

	line2 := dimStyle.Render(fmt.Sprintf("%d hosts", hosts))
	if included > 0 {
		line2 += dimStyle.Render(fmt.Sprintf("  ·  %d included", included))
	}
	line2 += dimStyle.Render("  ·  read-only")
	if warnings > 0 {
		line2 += warnStyle.Render(fmt.Sprintf("  ·  %d warnings", warnings))
	}
	if m.isError && m.status != "" {
		line2 += errorStyle.Render("  ·  " + m.status)
	}

	return fitLine(line1, m.width) + "\n" + fitLine(line2, m.width)
}

func (m *model) footerView() string {
	keys := listKeys
	if m.showDetail {
		keys = detailKeys
	}

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, keyStyle.Render(k.key)+dimStyle.Render(" "+k.desc))
	}
	line := fitLine(strings.Join(parts, dimStyle.Render("  ·  ")), m.width)

	if m.showDetail {
		lines := m.detailLines()
		bodyH := m.height - 6
		if bodyH < 1 {
			bodyH = 1
		}
		off := m.detailOff
		if max := m.detailMaxOffset(); off > max {
			off = max
		}
		end := off + bodyH
		if end > len(lines) {
			end = len(lines)
		}
		if len(lines) > 0 {
			return line + "\n" + fitLine(dimStyle.Render(fmt.Sprintf("line %d-%d of %d", off+1, end, len(lines))), m.width)
		}
	}

	return line
}

func (m *model) detailView() string {
	h := m.selectedHost()
	if h == nil {
		return m.headerView() + "\n\n" + dimStyle.Render("no host selected") + "\n\n" + m.footerView()
	}

	lines := m.detailLines()
	bodyH := m.height - 6
	if bodyH < 1 {
		bodyH = 1
	}

	off := m.detailOff
	if max := m.detailMaxOffset(); off > max {
		off = max
	}
	if off < 0 {
		off = 0
	}
	end := off + bodyH
	if end > len(lines) {
		end = len(lines)
	}

	rendered := make([]string, 0, end-off)
	for _, line := range lines[off:end] {
		rendered = append(rendered, fitLine(line, m.width))
	}

	return m.headerView() + "\n\n" + strings.Join(rendered, "\n") + "\n\n" + m.footerView()
}

func (m *model) detailLines() []string {
	h := m.selectedHost()
	if h == nil || m.cfg == nil {
		return nil
	}

	inherited := m.cfg.Inherited(h)

	keyWidth := 12
	for _, o := range append(append([]Option{}, h.Options...), inherited...) {
		if len(o.Key) > keyWidth {
			keyWidth = len(o.Key)
		}
	}
	if keyWidth > 26 {
		keyWidth = 26
	}
	pad := func(key string) string {
		return fmt.Sprintf("%-*s", keyWidth, key)
	}

	var lines []string
	add := func(label, value string) {
		lines = append(lines, labelStyle.Render(fmt.Sprintf("%-10s", label))+" "+value)
	}

	add("alias", h.Alias)
	add("source", fmt.Sprintf("%s:%d", shortPath(h.Source), h.Line))
	if len(h.Patterns) > 1 {
		add("patterns", strings.Join(h.Patterns, ", "))
	}

	user, hostname, port := m.cfg.Effective(h)
	add("effective", fmt.Sprintf("%s@%s:%s", user, hostname, port))

	lines = append(lines, "", dimStyle.Render("options"))
	if len(h.Options) == 0 {
		lines = append(lines, dimStyle.Render("  (none)"))
	}
	for _, o := range h.Options {
		lines = append(lines, "  "+labelStyle.Render(pad(o.Key))+" "+o.Value)
	}

	if len(inherited) > 0 {
		lines = append(lines, "", dimStyle.Render("inherited from defaults"))
		for _, o := range inherited {
			lines = append(lines, "  "+labelStyle.Render(pad(o.Key))+" "+o.Value)
		}
	}

	return lines
}

func (m *model) helpView() string {
	lines := []string{
		titleStyle.Render("keys"),
		"",
	}
	for _, k := range []keyHelp{
		{"enter", "connect to the selected host"},
		{"/", "filter hosts (alias, host, user, port)"},
		{"esc", "clear filter / close panel"},
		{"d", "show every option for the selected host"},
		{"r", "reload the config from disk"},
		{"j/k", "move / scroll"},
		{"g/G", "jump to top / bottom"},
		{"?", "toggle this help"},
		{"q", "quit"},
	} {
		lines = append(lines, keyStyle.Render(fmt.Sprintf("%-8s", k.key))+dimStyle.Render(k.desc))
	}

	lines = append(lines, "", dimStyle.Render("config: "+shortPath(m.cfgPath)))
	if m.cfg != nil {
		lines = append(lines, dimStyle.Render(fmt.Sprintf("hosts: %d", len(m.cfg.Hosts))))
		if len(m.cfg.Warnings) > 0 {
			lines = append(lines, "", warnStyle.Render(fmt.Sprintf("warnings (%d)", len(m.cfg.Warnings))))
			for _, w := range m.cfg.Warnings {
				lines = append(lines, warnStyle.Render("  • "+w))
			}
		}
	}

	bodyH := m.height - 6
	if bodyH < 1 {
		bodyH = 1
	}
	if len(lines) > bodyH {
		lines = lines[:bodyH]
	}
	for i, line := range lines {
		lines[i] = fitLine(line, m.width)
	}

	return m.headerView() + "\n\n" + strings.Join(lines, "\n") + "\n\n" + m.footerView()
}

func fitLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return lipgloss.NewStyle().MaxWidth(width).MaxHeight(1).Render(s)
}
