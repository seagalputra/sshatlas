package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	modalBgStyle = lipgloss.NewStyle().
			Background(headerBgColor)
	modalTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor).
			Background(headerBgColor)
	modalDimStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Background(headerBgColor)
	modalErrorStyle = lipgloss.NewStyle().
			Foreground(dangerColor).
			Background(headerBgColor)
	modalBorderStyle = lipgloss.NewStyle().
				Foreground(accentColor).
				Background(headerBgColor)

	modalBgSeq = backgroundSequence(headerBgColor)
)

const (
	popupMarginX = 1
	popupMarginY = 0
)

func (m *Model) overlay(base, popup string) string {
	popup = lipgloss.NewStyle().Padding(popupMarginY, popupMarginX).Render(popup)
	x, y := popupOrigin(m.width, m.height, lipgloss.Width(popup), lipgloss.Height(popup))
	compositor := lipgloss.NewCompositor(
		lipgloss.NewLayer(base),
		lipgloss.NewLayer(popup).X(x).Y(y).Z(1),
	)

	canvas := lipgloss.NewCanvas(m.width, m.height)
	canvas.Compose(compositor)
	return canvas.Render()
}

func popupOrigin(width, height, popupWidth, popupHeight int) (int, int) {
	x := max((width-popupWidth)/2, 0)
	y := max((height-popupHeight)/2, 0)
	return x, y
}

func box(title string, lines []string, width int) string {
	width = max(width, 4)
	inner := width - 2

	titleText := " " + title + " "
	if lipgloss.Width(titleText) > inner-2 {
		titleText = lipgloss.NewStyle().MaxWidth(max(inner-2, 1)).Render(titleText)
	}
	fill := max(inner-1-lipgloss.Width(titleText), 0)
	top := modalBorderStyle.Render("╭─") +
		modalTitleStyle.Render(titleText) +
		modalBorderStyle.Render(strings.Repeat("─", fill)+"╮")

	body := make([]string, 0, len(lines)+2)
	body = append(body, top)
	for _, line := range lines {
		body = append(body, modalBorderStyle.Render("│")+
			modalBgStyle.Render(padRight(line, inner))+
			modalBorderStyle.Render("│"))
	}
	body = append(body, modalBorderStyle.Render("╰"+strings.Repeat("─", inner)+"╯"))
	for i, line := range body {
		body[i] = fillModalBackground(line) + "\x1b[m"
	}
	return strings.Join(body, "\n")
}

// fillModalBackground re-applies the modal background after ANSI resets in
// styled content. Lip Gloss renders nested styles as independent segments, so
// an inner reset would otherwise punch holes in the modal background.
func fillModalBackground(s string) string {
	if modalBgSeq == "" {
		return s
	}
	for _, reset := range []string{"\x1b[0m", "\x1b[49m"} {
		s = strings.ReplaceAll(s, reset, reset+modalBgSeq)
	}
	return strings.ReplaceAll(s, "\x1b[m", "\x1b[m"+modalBgSeq)
}

func backgroundSequence(c color.Color) string {
	rendered := lipgloss.NewStyle().Background(c).Render("x")
	if i := strings.Index(rendered, "x"); i >= 0 {
		return rendered[:i]
	}
	return ""
}

func padRight(s string, width int) string {
	w := lipgloss.Width(s)
	if w > width {
		return lipgloss.NewStyle().MaxWidth(width).Render(s)
	}
	return s + strings.Repeat(" ", width-w)
}
