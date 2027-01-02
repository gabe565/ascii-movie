package player

import (
	"charm.land/lipgloss/v2"
	"gabe565.com/ascii-movie/internal/movie"
	"github.com/charmbracelet/colorprofile"
)

type Styles struct {
	Screen   lipgloss.Style
	Progress lipgloss.Style
	Buttons  lipgloss.Style
	Active   lipgloss.Style
	Selected lipgloss.Style
}

func NewStyles(m *movie.Movie, hideControls bool, profile colorprofile.Profile, isDark, hasBackground bool) Styles {
	lightDark := lipgloss.LightDark(isDark)
	borderColor := lightDark(lipgloss.Color("7"), lipgloss.Color("8"))
	activeColor := lightDark(lipgloss.Color("8"), lipgloss.Color("12"))
	buttonsColor := lightDark(lipgloss.Color("7"), lipgloss.Color("8"))
	selectedColor := lightDark(lipgloss.Color("12"), lipgloss.Color("4"))

	screenStyle := lipgloss.NewStyle().
		Width(m.Width).
		Height(m.Height)

	if hideControls {
		return Styles{
			Screen: screenStyle,
		}
	}

	screenStyle = screenStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(m.Width + 2).
		Height(m.Height + 2)

	if hasBackground {
		screenStyle = screenStyle.Foreground(lightDark(lipgloss.Color("0"), lipgloss.Color("15")))
	}

	s := Styles{
		Screen: screenStyle,

		Progress: lipgloss.NewStyle().
			Margin(1, 0).
			Foreground(borderColor).
			Border(lipgloss.InnerHalfBlockBorder(), false, true).
			BorderForeground(borderColor),

		Buttons: lipgloss.NewStyle().
			Padding(0, 2).
			MarginBottom(1).
			Border(lipgloss.InnerHalfBlockBorder()).
			BorderForeground(buttonsColor).
			Background(buttonsColor).
			Foreground(lightDark(lipgloss.Color("15"), lipgloss.Color("7"))),
	}

	s.Active = s.Buttons.
		Background(activeColor).
		BorderForeground(activeColor).
		Bold(true)

	s.Selected = s.Buttons.
		Background(selectedColor).
		BorderForeground(selectedColor).
		Foreground(lipgloss.Color("15")).
		Bold(true)

	if profile <= colorprofile.ASCII {
		s.Buttons = s.Buttons.
			Padding(0, 2).
			Margin(1).
			Border(lipgloss.InnerHalfBlockBorder(), false)

		s.Active = s.Active.BorderStyle(lipgloss.DoubleBorder())
	}

	return s
}
