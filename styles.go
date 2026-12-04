package main

import "charm.land/lipgloss/v2"

var (
	accentColor = lipgloss.Color("#7aa2f7")
	mutedColor  = lipgloss.Color("#6b7280")
	dangerColor = lipgloss.Color("#f7768e")
	warnColor   = lipgloss.Color("#e0af68")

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
