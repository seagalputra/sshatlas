package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/seagalputra/sshatlas/internal/sshconfig"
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

	v := tea.NewView(pageStyle.Render(body))
	v.AltScreen = true
	v.WindowTitle = "sshatlas"
	return v
}

func (m *model) contentWidth() int {
	return max(m.width-2*pagePadX, 1)
}

func (m *model) contentHeight() int {
	return max(m.height-pagePadTop-pagePadBottom, 1)
}

func (m *model) listView() string {
	return m.headerView() + "\n\n" + m.list.View() + "\n\n" + m.footerView()
}

func (m *model) headerView() string {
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
		onHeader(dimStyle).Render("  |  "+sshconfig.ShortenPath(m.cfgPath)) +
		onHeader(dimStyle).Render(fmt.Sprintf("  |  %d hosts", hosts))
	if warnings > 0 {
		line += onHeader(warnStyle).Render(fmt.Sprintf("  |  %d warnings", warnings))
	}
	if m.isError && m.status != "" {
		line += onHeader(errorStyle).Render("  |  " + m.status)
	}

	width := m.contentWidth()
	line = fitLine(line, max(width-4, 1))
	return headerStyle.Width(width).Render(line)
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
	line := fitLine(strings.Join(parts, dimStyle.Render("  |  ")), m.contentWidth())

	return line
}

func (m *model) detailBodyHeight() int {
	// header (3: one line plus vertical padding) + blank + body + blank +
	// footer (1) = height, like the list view.
	return max(m.contentHeight()-6, 1)
}

func (m *model) detailView() string {
	h := m.selectedHost()
	if h == nil {
		return m.headerView() + "\n\n" + dimStyle.Render("no host selected") + "\n\n" + m.footerView()
	}

	lines := m.detailLines()
	bodyH := m.detailBodyHeight()

	off := m.detailOff
	if maxOff := m.detailMaxOffset(); off > maxOff {
		off = maxOff
	}
	if off < 0 {
		off = 0
	}
	end := min(off+bodyH, len(lines))

	rendered := make([]string, 0, bodyH)
	for _, line := range lines[off:end] {
		rendered = append(rendered, fitLine(line, m.contentWidth()))
	}
	for len(rendered) < bodyH {
		rendered = append(rendered, "")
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
	for _, o := range append(append([]sshconfig.Option{}, h.Options...), inherited...) {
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
	if len(h.Patterns) > 1 {
		add("patterns", strings.Join(h.Patterns, ", "))
	}

	ep := m.cfg.Effective(h)
	add("effective", fmt.Sprintf("%s@%s:%s", ep.User, ep.Hostname, ep.Port))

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
		{
			key:  "enter",
			desc: "connect to the selected host",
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
			key:  "d",
			desc: "show every option for the selected host",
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
			lines = append(lines, warnStyle.Render("  • "+w.Error()))
		}
	}

	bodyH := m.detailBodyHeight()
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

func fitLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return lipgloss.NewStyle().MaxWidth(width).MaxHeight(1).Render(s)
}
