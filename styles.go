package main

import "charm.land/lipgloss/v2"

// Colors are ANSI palette indexes, not hex values. The terminal resolves them
// against the active colorscheme, so the UI uses that scheme's own pink,
// red, yellow and muted tones and keeps matching when the scheme changes.
var (
	accentColor = lipgloss.Color("13") // bright magenta — the scheme's pink
	mutedColor  = lipgloss.Color("8")  // bright black — the scheme's dim text
	dangerColor = lipgloss.Color("9")  // bright red
	warnColor   = lipgloss.Color("11") // bright yellow

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	dimStyle   = lipgloss.NewStyle().Foreground(mutedColor)
	errorStyle = lipgloss.NewStyle().Foreground(dangerColor)
	warnStyle  = lipgloss.NewStyle().Foreground(warnColor)
	keyStyle   = lipgloss.NewStyle().Foreground(accentColor)
	labelStyle = lipgloss.NewStyle().Foreground(mutedColor)

	// pageStyle gives every screen some breathing room from the terminal edges.
	pageStyle = lipgloss.NewStyle().
			PaddingTop(pagePadTop).
			PaddingRight(pagePadX).
			PaddingBottom(pagePadBottom).
			PaddingLeft(pagePadX)
)

const (
	pagePadX      = 2
	pagePadTop    = 1
	pagePadBottom = 0
)
