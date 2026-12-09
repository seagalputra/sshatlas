package tui

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/seagalputra/sshatlas/internal/ssh"
)

type fakeStore struct {
	cfg       *ssh.Config
	created   ssh.HostInput
	updatedAs string
	updated   ssh.HostInput
	deleted   string
	loadErr   error
	createErr error
	updateErr error
	deleteErr error
}

func (f *fakeStore) Load() (*ssh.Config, error) {
	if f.loadErr != nil {
		return nil, f.loadErr
	}
	return f.cfg, nil
}

func (f *fakeStore) Create(in ssh.HostInput) error {
	f.created = in
	return f.createErr
}

func (f *fakeStore) Update(alias string, in ssh.HostInput) error {
	f.updatedAs = alias
	f.updated = in
	return f.updateErr
}

func (f *fakeStore) Delete(alias string) error {
	f.deleted = alias
	return f.deleteErr
}

func testModel(t *testing.T, hosts ...*ssh.Host) (*Model, *fakeStore) {
	t.Helper()
	store := &fakeStore{
		cfg: &ssh.Config{
			Path:  "/tmp/config",
			Hosts: hosts,
		},
	}
	return New(store, store.cfg.Path), store
}

func enterKey() tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: tea.KeyEnter}
}

func escKey() tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: tea.KeyEsc}
}

func TestAddPopupFlow(t *testing.T) {
	m, store := testModel(t)
	m.openAdd()

	if m.popup == nil || m.popup.kind != popupAddDSN {
		t.Fatal("add popup did not open on the DSN step")
	}
	m.popup.dsn.SetValue("user@127.0.0.1:4989")

	model, _ := m.handleKey(enterKey())
	m = model.(*Model)
	if m.popup == nil || m.popup.kind != popupAddAlias {
		t.Fatal("enter did not move to the alias step")
	}

	cmd := m.submitAdd()
	if cmd == nil {
		t.Fatal("submitAdd returned no command")
	}
	m.Update(cmd())

	if m.popup != nil {
		t.Fatal("popup did not close after a successful add")
	}
	if got, want := store.created.Alias, "127.0.0.1-4989"; got != want {
		t.Fatalf("alias = %q, want %q", got, want)
	}
	if got, want := store.created.User, "user"; got != want {
		t.Fatalf("user = %q, want %q", got, want)
	}
	if got, want := store.created.HostName, "127.0.0.1"; got != want {
		t.Fatalf("hostname = %q, want %q", got, want)
	}
	if got, want := store.created.Port, "4989"; got != want {
		t.Fatalf("port = %q, want %q", got, want)
	}
}

func TestAddPopupEscapeCancelsFromAliasStep(t *testing.T) {
	m, store := testModel(t)
	m.openAdd()
	m.popup.dsn.SetValue("user@127.0.0.1:4989")

	model, _ := m.handleKey(enterKey())
	m = model.(*Model)
	model, _ = m.handleKey(escKey())
	m = model.(*Model)

	if m.popup != nil {
		t.Fatal("escape did not cancel the add flow")
	}
	if store.created.Alias != "" {
		t.Fatalf("host was created with alias %q", store.created.Alias)
	}
}

func TestEditPopupPrefill(t *testing.T) {
	h := &ssh.Host{
		Alias:  "prod",
		Source: "/tmp/config",
		Options: []ssh.Option{
			{
				Key:   "HostName",
				Value: "10.0.0.1",
			},
			{
				Key:   "User",
				Value: "deploy",
			},
		},
	}
	m, _ := testModel(t, h)
	m.list.Select(0)
	m.openEdit()

	if m.popup == nil || m.popup.kind != popupEdit {
		t.Fatal("edit popup did not open")
	}
	if got, want := m.popup.dsn.Value(), "deploy@10.0.0.1:22"; got != want {
		t.Fatalf("dsn = %q, want %q", got, want)
	}
	if got, want := m.popup.alias.Value(), "prod"; got != want {
		t.Fatalf("alias = %q, want %q", got, want)
	}
}

func TestDeletePopup(t *testing.T) {
	h := &ssh.Host{
		Alias:  "prod",
		Source: "/tmp/config",
	}
	m, store := testModel(t, h)
	m.list.Select(0)
	m.openDelete()

	if m.popup == nil || m.popup.kind != popupDelete {
		t.Fatal("delete popup did not open")
	}
	_, cmd := m.handleKey(tea.KeyPressMsg{
		Text: "y",
		Code: 'y',
	})
	if cmd == nil {
		t.Fatal("delete returned no command")
	}
	m.Update(cmd())
	if got, want := store.deleted, "prod"; got != want {
		t.Fatalf("deleted = %q, want %q", got, want)
	}
}

func TestPopupViews(t *testing.T) {
	m, _ := testModel(t)
	m.openAdd()

	if got := m.View().Content; !strings.Contains(got, "Add Host - 1/2") {
		t.Fatalf("view missing first add step:\n%s", got)
	}

	m.popup.dsn.SetValue("user@127.0.0.1:4989")
	model, _ := m.handleKey(enterKey())
	m = model.(*Model)

	view := m.View().Content
	if !strings.Contains(view, "Add Host - 2/2") {
		t.Fatalf("view missing second add step:\n%s", view)
	}
	if strings.Contains(view, "user@host:port") {
		t.Fatalf("second add step still shows the DSN placeholder:\n%s", view)
	}
}

func TestDetailPopup(t *testing.T) {
	h := &ssh.Host{
		Alias:  "prod",
		Source: "/tmp/config",
		Options: []ssh.Option{
			{
				Key:   "HostName",
				Value: "10.0.0.1",
			},
		},
	}
	m, _ := testModel(t, h)
	m.list.Select(0)
	m.openDetail()

	view := m.View().Content
	for _, want := range []string{"Host prod", "source", "options", "HostName"} {
		if !strings.Contains(view, want) {
			t.Fatalf("detail view missing %q:\n%s", want, view)
		}
	}
}

func TestPopupOrigin(t *testing.T) {
	tests := []struct {
		name                    string
		width, height           int
		popupWidth, popupHeight int
		wantX, wantY            int
	}{
		{
			name:        "centered",
			width:       80,
			height:      24,
			popupWidth:  40,
			popupHeight: 10,
			wantX:       20,
			wantY:       7,
		},
		{
			name:        "smaller terminal",
			width:       40,
			height:      10,
			popupWidth:  80,
			popupHeight: 20,
			wantX:       0,
			wantY:       0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y := popupOrigin(tt.width, tt.height, tt.popupWidth, tt.popupHeight)
			if x != tt.wantX || y != tt.wantY {
				t.Fatalf("popupOrigin = (%d,%d), want (%d,%d)", x, y, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestPopupCentered(t *testing.T) {
	m, _ := testModel(t)
	m.width, m.height = 80, 24
	m.list.SetSize(m.contentWidth(), m.listHeight())
	m.openAdd()

	content := stripANSI(m.View().Content)
	lines := strings.Split(content, "\n")
	titleRow := -1
	titleCol := -1
	for row, line := range lines {
		col := strings.Index(line, "╭─ Add Host - 1/2")
		if col >= 0 {
			titleRow, titleCol = row, col
			break
		}
	}
	if titleRow < 0 {
		t.Fatalf("add popup not found in view:\n%s", content)
	}

	// The popup is centered with a one-column margin on each side.
	popup := m.popupView()
	totalWidth := lipgloss.Width(popup) + 2*popupMarginX
	totalHeight := lipgloss.Height(popup) + 2*popupMarginY
	if want := (80-totalWidth)/2 + popupMarginX; titleCol != want {
		t.Fatalf("popup column = %d, want %d", titleCol, want)
	}
	if want := (24-totalHeight)/2 + popupMarginY; titleRow != want {
		t.Fatalf("popup row = %d, want %d", titleRow, want)
	}
}

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")

func TestViewsFitMinimumTerminal(t *testing.T) {
	h := &ssh.Host{
		Alias:  "prod",
		Source: "/tmp/config",
		Options: []ssh.Option{
			{
				Key:   "HostName",
				Value: "10.0.0.1",
			},
		},
	}
	m, _ := testModel(t, h)
	m.width, m.height = 40, 10
	m.list.SetSize(m.contentWidth(), m.listHeight())

	tests := []struct {
		name string
		open func()
	}{
		{
			name: "add",
			open: func() {
				m.openAdd()
			},
		},
		{
			name: "edit",
			open: func() {
				m.list.Select(0)
				m.openEdit()
			},
		},
		{
			name: "delete",
			open: func() {
				m.list.Select(0)
				m.openDelete()
			},
		},
		{
			name: "detail",
			open: func() {
				m.list.Select(0)
				m.openDetail()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m.popup = nil
			tt.open()
			content := stripANSI(m.View().Content)
			lines := strings.Split(content, "\n")
			if len(lines) > 10 {
				t.Fatalf("view has %d lines", len(lines))
			}
			for _, line := range lines {
				if got := lipgloss.Width(line); got > 40 {
					t.Fatalf("line width = %d, want <= 40: %q", got, line)
				}
			}
		})
	}
}

func TestBoxReappliesBackground(t *testing.T) {
	if modalBgSeq == "" {
		t.Skip("terminal has no background color")
	}
	rendered := box("Title", []string{"\x1b[90mkey\x1b[m value"}, 40)
	if !strings.Contains(rendered, "\x1b[m"+modalBgSeq+" value") {
		t.Fatalf("background was not restored after a reset: %q", rendered)
	}
}

func TestBoxWidth(t *testing.T) {
	const width = 40
	rendered := box("Add Host - 1/2", []string{"", "  hello", ""}, width)
	for _, line := range strings.Split(rendered, "\n") {
		if got := lipgloss.Width(line); got != width {
			t.Fatalf("line width = %d, want %d:\n%q", got, width, line)
		}
	}
}
