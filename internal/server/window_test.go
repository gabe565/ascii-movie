package server

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
)

func Test_filterMsg(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.Msg
		want tea.Msg
	}{
		{"normal", tea.WindowSizeMsg{Width: 120, Height: 40}, tea.WindowSizeMsg{Width: 120, Height: 40}},
		{"missing", tea.WindowSizeMsg{}, tea.WindowSizeMsg{Width: defaultWidth, Height: defaultHeight}},
		{"huge", tea.WindowSizeMsg{Width: 65535, Height: 65535}, tea.WindowSizeMsg{Width: maxWidth, Height: maxHeight}},
		{"suspend", tea.SuspendMsg{}, tea.ResumeMsg{}},
		{"other", tea.FocusMsg{}, tea.FocusMsg{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, filterMsg(nil, tt.msg))
		})
	}
}
