package server

import tea "charm.land/bubbletea/v2"

const (
	defaultWidth  = 80
	defaultHeight = 24
	maxWidth      = 500
	maxHeight     = 200
)

func clampSize(width, height int) (int, int) {
	if width <= 0 {
		width = defaultWidth
	}
	if height <= 0 {
		height = defaultHeight
	}
	return min(width, maxWidth), min(height, maxHeight)
}

//nolint:ireturn
func filterMsg(_ tea.Model, msg tea.Msg) tea.Msg {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		msg.Width, msg.Height = clampSize(msg.Width, msg.Height)
		return msg
	case tea.SuspendMsg:
		return tea.ResumeMsg{}
	}
	return msg
}
