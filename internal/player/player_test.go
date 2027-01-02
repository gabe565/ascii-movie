package player

import (
	"image/color"
	"testing"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"gabe565.com/ascii-movie/internal/movie"
	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestPlayer(t *testing.T) *Player {
	t.Helper()
	m, err := movie.Load("", 1)
	require.NoError(t, err)
	p := NewPlayer(&m)
	t.Cleanup(p.Close)
	p.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return p
}

func waitZone(t *testing.T, p *Player, id string) (int, int, int) {
	t.Helper()
	p.View()
	require.Eventually(t, func() bool { return !p.zone.Get(id).IsZero() }, time.Second, time.Millisecond)
	z := p.zone.Get(id)
	return z.StartX, z.EndX, (z.StartY + z.EndY) / 2
}

func TestPlayer_space(t *testing.T) {
	p := newTestPlayer(t)
	msg := tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	assert.True(t, key.Matches(msg, p.keymap.choose))

	_, cmd := p.Update(msg)
	require.NotNil(t, cmd)
	assert.Equal(t, ButtonPlayPause, cmd())
}

func TestPlayer_mouse(t *testing.T) {
	p := newTestPlayer(t)

	t.Run("zones match the centered position", func(t *testing.T) {
		startX, endX, y := waitZone(t, p, "progress")
		assert.InDelta(t, 120/2, (startX+endX)/2, 1)
		assert.Greater(t, y, p.movie.Height)
	})

	t.Run("click progress bar", func(t *testing.T) {
		startX, endX, y := waitZone(t, p, "progress")

		p.Update(tea.MouseClickMsg{X: endX, Y: y, Button: tea.MouseLeft})
		assert.Greater(t, p.frame, len(p.movie.Frames)*9/10)

		p.Update(tea.MouseClickMsg{X: startX, Y: y, Button: tea.MouseLeft})
		assert.Equal(t, 0, p.frame)
	})

	t.Run("drag progress bar", func(t *testing.T) {
		startX, endX, y := waitZone(t, p, "progress")
		x := (startX + endX) / 2

		p.Update(tea.MouseMotionMsg{X: x, Y: y})
		assert.Equal(t, 0, p.frame)

		p.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft})
		assert.Positive(t, p.frame)
	})

	t.Run("click button", func(t *testing.T) {
		startX, _, y := waitZone(t, p, Button2xForward.String())
		_, cmd := p.Update(tea.MouseClickMsg{X: startX + 1, Y: y, Button: tea.MouseLeft})
		require.NotNil(t, cmd)
		assert.Equal(t, Button2xForward, cmd())
	})
}

func TestPlayer_styles(t *testing.T) {
	p := newTestPlayer(t)
	dark := p.buttonsCache.String()

	p.Update(tea.BackgroundColorMsg{Color: color.White})
	light := p.buttonsCache.String()
	assert.NotEqual(t, dark, light)

	p.Update(tea.ColorProfileMsg{Profile: colorprofile.ASCII})
	assert.NotEqual(t, light, p.buttonsCache.String())
}

func TestPlayer_shortTerminal(t *testing.T) {
	p := newTestPlayer(t)
	p.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	p.Update(tea.KeyPressMsg{Code: '?', Text: "?"})

	content := p.View().Content
	assert.Equal(t, 24, lipgloss.Height(content))
	assert.Contains(t, content, "step forward")

	_, endX, y := waitZone(t, p, "progress")
	p.Update(tea.MouseClickMsg{X: endX, Y: y, Button: tea.MouseLeft})
	assert.Positive(t, p.frame)
}
