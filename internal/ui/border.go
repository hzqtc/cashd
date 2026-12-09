package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Build a custom border top for lipgloss that embeds a title in it
func getBorderTopWithTitle(title string, width int) string {
	const filler = "─"
	const lead = 1

	if width <= 0 {
		return ""
	}
	titleWidth := lipgloss.Width(title)
	if width <= titleWidth {
		return truncateToWidth(title, width)
	}

	left := min(lead, width-titleWidth)
	right := width - titleWidth - left

	return strings.Repeat(filler, left) + title + strings.Repeat(filler, right)
}

func truncateToWidth(s string, maxWidth int) string {
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > maxWidth {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	return b.String()
}

func getRoundedBorderWithTitle(title string, width int) lipgloss.Border {
	return lipgloss.Border{
		Top:         getBorderTopWithTitle(title, width),
		Bottom:      roundedBorder.Bottom,
		Left:        roundedBorder.Left,
		Right:       roundedBorder.Right,
		TopLeft:     roundedBorder.TopLeft,
		TopRight:    roundedBorder.TopRight,
		BottomLeft:  roundedBorder.BottomLeft,
		BottomRight: roundedBorder.BottomRight,
	}
}
