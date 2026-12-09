package tui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/seagalputra/sshatlas/internal/ssh"
)

type popupKind int

const (
	popupAddDSN popupKind = iota + 1
	popupAddAlias
	popupEdit
	popupDelete
	popupDetail
)

type popup struct {
	kind      popupKind
	dsn       textinput.Model
	alias     textinput.Model
	focus     int
	host      *ssh.Host
	nextAlias string
	off       int
	err       string
	busy      bool
}

func (p *popup) acceptsWriteError() bool {
	return p.kind == popupAddDSN || p.kind == popupAddAlias || p.kind == popupEdit
}

func (p *popup) keys() []keyHelp {
	switch p.kind {
	case popupAddDSN:
		return addDSNKeys
	case popupAddAlias:
		return addAliasKeys
	case popupEdit:
		return editKeys
	case popupDelete:
		return deleteKeys
	case popupDetail:
		return detailKeys
	}
	return listKeys
}

func (m *Model) openAdd() tea.Cmd {
	p := &popup{
		kind:  popupAddDSN,
		dsn:   newPopupInput("user@host:port"),
		alias: newPopupInput("alias (optional)"),
	}
	m.popup = p
	m.resizePopupInputs()
	return p.dsn.Focus()
}

func (m *Model) openEdit() tea.Cmd {
	h := m.selectedHost()
	if h == nil || m.cfg == nil {
		return nil
	}

	ep := m.cfg.Effective(h)
	dsn := newPopupInput("user@host:port")
	dsn.Prompt = "DSN    "
	dsn.SetValue(formatDSN(ep.User, ep.Hostname, ep.Port))

	alias := newPopupInput("alias (optional)")
	alias.Prompt = "alias  "
	alias.SetValue(h.Alias)

	m.popup = &popup{
		kind:  popupEdit,
		dsn:   dsn,
		alias: alias,
		host:  h,
	}
	m.resizePopupInputs()
	return m.popup.dsn.Focus()
}

func (m *Model) openDelete() {
	h := m.selectedHost()
	if h == nil {
		return
	}
	m.popup = &popup{
		kind:      popupDelete,
		host:      h,
		nextAlias: m.neighborAlias(h.Alias),
	}
}

func (m *Model) openDetail() {
	h := m.selectedHost()
	if h == nil {
		return
	}
	m.popup = &popup{
		kind: popupDetail,
		host: h,
	}
}

func (m *Model) popupView() string {
	if m.popup == nil {
		return ""
	}
	switch m.popup.kind {
	case popupAddDSN, popupAddAlias:
		return m.addPopupView()
	case popupEdit:
		return m.editPopupView()
	case popupDelete:
		return m.deletePopupView()
	case popupDetail:
		return m.detailPopupView()
	}
	return ""
}

func (m *Model) addPopupView() string {
	p := m.popup
	width := m.formPopupWidth()
	input := p.dsn
	title := "Add Host - 1/2"
	if p.kind == popupAddAlias {
		input = p.alias
		title = "Add Host - 2/2"
	}

	lines := []string{
		"",
		"  " + input.View(),
	}
	if p.err != "" {
		lines = append(lines, "  "+modalErrorStyle.Render(fitLine("! "+p.err, width-6)))
	}
	lines = append(lines, "")
	return box(title, lines, width)
}

func (m *Model) editPopupView() string {
	p := m.popup
	width := m.formPopupWidth()
	lines := []string{
		"",
		"  " + modalDimStyle.Render(fitLine("source "+ssh.ShortenPath(p.host.Source), width-6)),
		"",
		"  " + p.dsn.View(),
		"  " + p.alias.View(),
	}
	if len(p.host.Patterns) > 1 {
		shared := "shared " + strings.Join(p.host.Patterns, ", ")
		lines = append(lines, "  "+modalDimStyle.Render(fitLine(shared, width-6)))
	}
	if p.err != "" {
		lines = append(lines, "  "+modalErrorStyle.Render(fitLine("! "+p.err, width-6)))
	}
	lines = append(lines, "")
	return box("Edit Host", lines, width)
}

func (m *Model) deletePopupView() string {
	p := m.popup
	width := m.formPopupWidth()
	ep := m.cfg.Effective(p.host)
	lines := []string{
		"",
		"  " + modalTitleStyle.Render(fitLine(p.host.Alias, width-6)),
		"  " + modalDimStyle.Render(fitLine(formatDSN(ep.User, ep.Hostname, ep.Port), width-6)),
		"  " + modalDimStyle.Render(fitLine("source "+ssh.ShortenPath(p.host.Source), width-6)),
	}
	if len(p.host.Patterns) > 1 {
		shared := "shared " + strings.Join(p.host.Patterns, ", ")
		lines = append(lines, "  "+modalDimStyle.Render(fitLine(shared, width-6)))
	}
	lines = append(lines, "")
	return box("Delete Host", lines, width)
}

func newPopupInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = placeholder
	ti.SetStyles(popupInputStyles())
	return ti
}

func popupInputStyles() textinput.Styles {
	styles := textinput.DefaultDarkStyles()
	bg := headerBgColor

	styles.Focused.Text = lipgloss.NewStyle().Background(bg)
	styles.Blurred.Text = lipgloss.NewStyle().
		Background(bg).
		Foreground(mutedColor)
	styles.Focused.Placeholder = lipgloss.NewStyle().
		Background(bg).
		Foreground(mutedColor)
	styles.Blurred.Placeholder = lipgloss.NewStyle().
		Background(bg).
		Foreground(mutedColor)
	styles.Focused.Prompt = lipgloss.NewStyle().
		Background(bg).
		Foreground(accentColor)
	styles.Blurred.Prompt = lipgloss.NewStyle().
		Background(bg).
		Foreground(mutedColor)
	styles.Cursor.Color = accentColor
	styles.Cursor.Blink = true
	return styles
}

func (m *Model) resizePopupInputs() {
	p := m.popup
	if p == nil {
		return
	}
	width := m.formPopupWidth()
	avail := width - 2 - 4
	p.dsn.SetWidth(max(avail-lipgloss.Width(p.dsn.Prompt), 8))
	p.alias.SetWidth(max(avail-lipgloss.Width(p.alias.Prompt), 8))
}

func (m *Model) formPopupWidth() int {
	maxWidth := 48
	if m.popup != nil {
		switch m.popup.kind {
		case popupAddDSN, popupAddAlias:
			maxWidth = 44
		case popupEdit:
			maxWidth = 52
		}
	}
	return min(max(m.width-8, 32), maxWidth)
}
