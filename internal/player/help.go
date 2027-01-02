package player

import (
	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
)

func newHelp() help.Model {
	return help.Model{
		ShortSeparator: " • ",
		FullSeparator:  "    ",
		Ellipsis:       "…",
	}
}

func newHelpStyles(isDark bool) help.Styles {
	lightDark := lipgloss.LightDark(isDark)

	keyStyle := lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("246"), lipgloss.Color("242")))
	descStyle := lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("249"), lipgloss.Color("239")))
	sepStyle := lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("253"), lipgloss.Color("237")))

	return help.Styles{
		ShortKey:       keyStyle,
		ShortDesc:      descStyle,
		ShortSeparator: sepStyle,
		Ellipsis:       sepStyle,
		FullKey:        keyStyle,
		FullDesc:       descStyle,
		FullSeparator:  sepStyle,
	}
}
