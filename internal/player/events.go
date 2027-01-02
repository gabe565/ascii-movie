package player

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
)

type frameTickMsg time.Time

func tick(ctx context.Context, d time.Duration, msg tea.Msg) tea.Cmd {
	return func() tea.Msg {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(d):
			return msg
		}
	}
}
