package tui

import (
	"fmt"
	"strings"

	"github.com/seagalputra/sshatlas/internal/ssh"
)

func (m *Model) detailLines(h *ssh.Host) []string {
	if h == nil || m.cfg == nil {
		return nil
	}

	inherited := m.cfg.Inherited(h)

	keyWidth := 12
	for _, o := range append(append([]ssh.Option{}, h.Options...), inherited...) {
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
	add("source", ssh.ShortenPath(h.Source))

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

func (m *Model) detailPopupView() string {
	p := m.popup
	width := m.detailPopupWidth()
	inner := width - 2
	contentWidth := max(inner-4, 1)

	lines := m.detailLines(p.host)
	bodyH := min(max(len(lines), 1), m.detailBodyHeight())
	maxOff := max(len(lines)-bodyH, 0)
	off := min(max(p.off, 0), maxOff)
	p.off = off

	rendered := make([]string, 0, bodyH)
	end := min(off+bodyH, len(lines))
	for _, line := range lines[off:end] {
		rendered = append(rendered, "  "+fitLine(line, contentWidth))
	}
	for len(rendered) < bodyH {
		rendered = append(rendered, "")
	}

	return box("Host "+p.host.Alias, rendered, width)
}

func (m *Model) detailBodyHeight() int {
	return max(m.height-6, 1)
}

func (m *Model) detailMaxOffset() int {
	if m.popup == nil || m.popup.host == nil {
		return 0
	}
	return max(len(m.detailLines(m.popup.host))-m.detailBodyHeight(), 0)
}

func (m *Model) detailPopupWidth() int {
	return min(max(m.width-4, 32), 76)
}
