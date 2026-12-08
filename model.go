package main

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/seagalputra/sshatlas/internal/sshconfig"
)

type model struct {
	cfgPath string
	cfg     *sshconfig.Config
	list    list.Model
	width   int
	height  int
	ready   bool

	showDetail bool
	showHelp   bool
	detailOff  int

	status  string
	isError bool
}

func newModel(cfgPath string) *model {
	m := &model{
		cfgPath: cfgPath,
		width:   80,
		height:  24,
	}
	m.reload("")
	m.ready = true
	return m
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.list.SetSize(m.contentWidth(), m.listHeight())
		return m, nil

	case sshFinishedMsg:
		m.status, m.isError = describeSSHResult(msg)
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if key == "ctrl+c" {
		return m, tea.Quit
	}

	if m.showHelp {
		return m.handleHelpKey(key)
	}

	if m.showDetail {
		return m.handleDetailKey(key)
	}

	// While the filter input is active every key belongs to the list.
	if m.list.FilterState() == list.Filtering {
		return m.updateList(msg)
	}

	return m.handleListKey(msg)
}

func (m *model) handleHelpKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "?", "q":
		m.showHelp = false
	}
	return m, nil
}

func (m *model) handleDetailKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "d":
		m.showDetail = false
	case "q":
		return m, tea.Quit
	case "j", "down":
		if m.detailOff < m.detailMaxOffset() {
			m.detailOff++
		}
	case "k", "up":
		if m.detailOff > 0 {
			m.detailOff--
		}
	case "g", "home":
		m.detailOff = 0
	case "G", "end":
		m.detailOff = m.detailMaxOffset()
	case "enter":
		return m, m.connect()
	case "r":
		m.reload(m.selectedAlias())
	case "?":
		m.showHelp = true
	}
	return m, nil
}

func (m *model) handleListKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit

	case "enter":
		if m.selectedHost() != nil {
			return m, m.connect()
		}
		return m, nil

	case "r":
		m.reload(m.selectedAlias())
		return m, nil

	case "d":
		if m.selectedHost() != nil {
			m.showDetail = true
			m.detailOff = 0
		}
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

func (m *model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *model) reload(selectAlias string) {
	cfg, err := sshconfig.Load(m.cfgPath)
	if err != nil {
		m.cfg = &sshconfig.Config{
			Path: m.cfgPath,
		}
		m.status = fmt.Sprintf("load failed: %v", err)
		m.isError = true
	} else {
		m.cfg = cfg
		m.isError = false
		m.status = ""
	}
	m.rebuildList(selectAlias)
}

func (m *model) rebuildList(selectAlias string) {
	items := make([]list.Item, 0, len(m.cfg.Hosts))
	for _, h := range m.cfg.Hosts {
		items = append(items, hostItem{
			host: h,
			cfg:  m.cfg,
		})
	}

	delegate := list.NewDefaultDelegate()
	delegate.SetHeight(2)
	// Normal rows keep the terminal's default text color. Only the accent and
	// the dim tones come from the palette, so the list blends into whatever
	// colorscheme is active instead of carrying colors of its own.
	delegate.Styles.NormalTitle = lipgloss.NewStyle().Padding(0, 0, 0, 2)
	delegate.Styles.NormalDesc = lipgloss.NewStyle().
		Padding(0, 0, 0, 2).
		Foreground(mutedColor)
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		BorderForeground(accentColor).
		Foreground(accentColor)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		BorderForeground(accentColor).
		Foreground(mutedColor)
	delegate.Styles.DimmedTitle = delegate.Styles.DimmedTitle.
		Foreground(mutedColor)
	delegate.Styles.DimmedDesc = delegate.Styles.DimmedDesc.
		Foreground(mutedColor)
	delegate.Styles.FilterMatch = lipgloss.NewStyle().
		Foreground(accentColor).
		Underline(true)

	if !m.ready {
		m.list = list.New(items, delegate, m.contentWidth(), m.listHeight())
	} else {
		m.list.SetDelegate(delegate)
		m.list.SetItems(items)
	}
	m.list.SetShowTitle(false)
	m.list.SetShowStatusBar(false)
	m.list.SetShowHelp(false)
	m.list.SetShowPagination(true)
	m.list.SetFilteringEnabled(true)
	m.list.SetStatusBarItemName("host", "hosts")
	m.list.ResetFilter()

	if selectAlias != "" {
		for i, h := range m.cfg.Hosts {
			if h.Alias == selectAlias {
				m.list.Select(i)
				break
			}
		}
	}
	m.list.SetSize(m.contentWidth(), m.listHeight())
	themeList(&m.list)
}

// themeList pulls the pieces of the bubbles list that still ship hardcoded
// colors (pagination dots, filter prompt, empty state) back onto the palette.
func themeList(l *list.Model) {
	l.Styles.ActivePaginationDot = lipgloss.NewStyle().Foreground(accentColor).SetString("•")
	l.Styles.InactivePaginationDot = lipgloss.NewStyle().Foreground(mutedColor).SetString("•")
	l.Paginator.ActiveDot = l.Styles.ActivePaginationDot.String()
	l.Paginator.InactiveDot = l.Styles.InactivePaginationDot.String()

	l.Styles.ArabicPagination = lipgloss.NewStyle().Foreground(mutedColor)
	l.Styles.NoItems = lipgloss.NewStyle().Foreground(mutedColor)
	l.Styles.StatusEmpty = lipgloss.NewStyle().Foreground(mutedColor)
	l.Styles.StatusBarFilterCount = lipgloss.NewStyle().Foreground(mutedColor)

	filter := l.FilterInput.Styles()
	filter.Focused.Prompt = lipgloss.NewStyle().Foreground(accentColor)
	filter.Blurred.Prompt = lipgloss.NewStyle().Foreground(accentColor)
	filter.Focused.Placeholder = lipgloss.NewStyle().Foreground(mutedColor)
	filter.Blurred.Placeholder = lipgloss.NewStyle().Foreground(mutedColor)
	filter.Focused.Suggestion = lipgloss.NewStyle().Foreground(mutedColor)
	filter.Blurred.Suggestion = lipgloss.NewStyle().Foreground(mutedColor)
	filter.Cursor.Color = accentColor
	l.FilterInput.SetStyles(filter)
}

func (m *model) listHeight() int {
	return max(m.contentHeight()-6, 1)
}

func (m *model) selectedHost() *sshconfig.Host {
	it := m.list.SelectedItem()
	if it == nil {
		return nil
	}
	hi, ok := it.(hostItem)
	if !ok {
		return nil
	}
	return hi.host
}

func (m *model) selectedAlias() string {
	if h := m.selectedHost(); h != nil {
		return h.Alias
	}
	return ""
}

func (m *model) connect() tea.Cmd {
	h := m.selectedHost()
	if h == nil {
		return nil
	}
	m.status = "connecting to " + h.Alias + "…"
	m.isError = false
	return connectCmd(m.cfgPath, h.Alias)
}

func (m *model) detailMaxOffset() int {
	bodyH := m.detailBodyHeight()
	maxOff := len(m.detailLines()) - bodyH
	if maxOff < 0 {
		maxOff = 0
	}
	return maxOff
}

type hostItem struct {
	host *sshconfig.Host
	cfg  *sshconfig.Config
}

func (i hostItem) Title() string {
	return i.host.Alias
}

func (i hostItem) Description() string {
	ep := i.cfg.Effective(i.host)
	return fmt.Sprintf("%s@%s:%s", ep.User, ep.Hostname, ep.Port)
}

func (i hostItem) FilterValue() string {
	ep := i.cfg.Effective(i.host)
	return strings.Join([]string{
		i.host.Alias,
		ep.Hostname,
		ep.User,
		ep.Port,
		i.cfg.IdentityFile(i.host),
	}, " ")
}
