package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/seagalputra/sshatlas/internal/ssh"
)

type hostStore interface {
	Load() (*ssh.Config, error)
	Create(ssh.HostInput) error
	Update(alias string, in ssh.HostInput) error
	Delete(alias string) error
}

// Model is the Bubble Tea model for the host list.
type Model struct {
	cfgPath string
	store   hostStore
	cfg     *ssh.Config
	list    list.Model
	width   int
	height  int
	ready   bool

	showHelp bool
	popup    *popup

	status  string
	isError bool
}

// New returns a model backed by store for the config at cfgPath.
func New(store hostStore, cfgPath string) *Model {
	m := &Model{
		cfgPath: cfgPath,
		store:   store,
		width:   80,
		height:  24,
	}
	m.reload("")
	m.ready = true
	return m
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.list.SetSize(m.contentWidth(), m.listHeight())
		m.resizePopupInputs()
		return m, nil

	case sshFinishedMsg:
		m.status, m.isError = ssh.DescribeResult(msg.alias, msg.err)
		return m, nil

	case writeResultMsg:
		return m.handleWriteResult(msg)

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}

	if m.popup != nil {
		return m, m.updatePopupMsg(msg)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) reload(selectAlias string) {
	cfg, err := m.store.Load()
	if err != nil {
		m.cfg = &ssh.Config{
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

func (m *Model) rebuildList(selectAlias string) {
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

func (m *Model) listHeight() int {
	return max(m.contentHeight()-6, 1)
}

func (m *Model) selectedHost() *ssh.Host {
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

func (m *Model) selectedAlias() string {
	if h := m.selectedHost(); h != nil {
		return h.Alias
	}
	return ""
}

func (m *Model) connect() tea.Cmd {
	return m.connectHost(m.selectedHost())
}

func (m *Model) connectHost(h *ssh.Host) tea.Cmd {
	if h == nil {
		return nil
	}
	m.status = "connecting to " + h.Alias + "…"
	m.isError = false
	return connectCmd(m.cfgPath, h.Alias)
}

func (m *Model) neighborAlias(alias string) string {
	for i, h := range m.cfg.Hosts {
		if h.Alias != alias {
			continue
		}
		if i+1 < len(m.cfg.Hosts) {
			return m.cfg.Hosts[i+1].Alias
		}
		if i > 0 {
			return m.cfg.Hosts[i-1].Alias
		}
		break
	}
	return ""
}

func (m *Model) hostAliases() []string {
	aliases := make([]string, 0, len(m.cfg.Hosts))
	for _, h := range m.cfg.Hosts {
		aliases = append(aliases, h.Alias)
	}
	return aliases
}

type hostItem struct {
	host *ssh.Host
	cfg  *ssh.Config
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
