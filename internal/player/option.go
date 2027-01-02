package player

import "log/slog"

type Option func(*Player)

func WithLogger(l *slog.Logger) Option {
	return func(player *Player) {
		player.log = l
	}
}

func WithHideControls(hideControls bool) Option {
	return func(player *Player) {
		player.hideControls = hideControls
	}
}

func WithAltScreen(enabled bool) Option {
	return func(player *Player) {
		player.altScreen = enabled
	}
}

func WithMouse(enabled bool) Option {
	return func(player *Player) {
		player.mouseEnabled = enabled
	}
}
