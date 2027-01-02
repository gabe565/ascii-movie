package player

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"gabe565.com/ascii-movie/internal/movie"
	"github.com/charmbracelet/colorprofile"
	zone "github.com/lrstanley/bubblezone/v2"
)

func NewPlayer(m *movie.Movie, opts ...Option) *Player {
	playCtx, playCancel := context.WithCancel(context.Background())
	player := &Player{
		profile:        colorprofile.TrueColor,
		isDark:         true,
		movie:          m,
		log:            slog.Default(),
		start:          time.Now(),
		zone:           zone.New(),
		speed:          1,
		selectedButton: ButtonPlayPause,
		activeButton:   Button1xForward,
		playCtx:        playCtx,
		playCancel:     playCancel,
		keymap:         newKeymap(),
		altScreen:      true,
		mouseEnabled:   true,
	}
	player.buttonsCache = NewCache(player.ButtonsView)
	player.helpCache = NewCache(player.HelpView)

	for _, opt := range opts {
		opt(player)
	}

	player.help = newHelp()
	player.updateStyles()

	if player.hideControls {
		player.zone.SetEnabled(false)
	}

	return player
}

type Player struct {
	profile       colorprofile.Profile
	isDark        bool
	hasBackground bool
	movie         *movie.Movie
	frame         int
	log           *slog.Logger
	start         time.Time
	zone          *zone.Manager

	hideControls bool
	speed        float64
	playCtx      context.Context
	playCancel   context.CancelFunc

	altScreen    bool
	mouseEnabled bool
	termWidth    int
	termHeight   int

	selectedButton Button
	activeButton   Button
	styles         Styles
	buttonsCache   *ViewCache

	keymap    keymap
	help      help.Model
	helpCache *ViewCache
}

func (p *Player) Init() tea.Cmd {
	cmd := tick(p.playCtx, p.movie.Frames[p.frame].Duration, frameTickMsg{})
	if p.hideControls {
		return cmd
	}
	return tea.Batch(cmd, tea.RequestBackgroundColor)
}

//nolint:gocyclo,ireturn
func (p *Player) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case frameTickMsg:
		var frameDiff int
		switch {
		case p.speed >= 0:
			frameDiff = 1
			if p.frame+frameDiff >= len(p.movie.Frames) {
				return p, tea.Quit
			}
		case p.frame <= 0:
			p.speed = 1
			p.activeButton = Button1xForward
			p.pause()
			return p, nil
		default:
			frameDiff = -1
		}
		p.frame += frameDiff
		speed := p.speed
		if speed < 0 {
			speed *= -1
		}
		duration := p.movie.Frames[p.frame].CalcDuration(speed)
		for duration < time.Second/15 {
			if p.frame+frameDiff >= len(p.movie.Frames) {
				return p, tea.Quit
			} else if p.frame+frameDiff <= 0 {
				p.speed = 1
				p.activeButton = Button1xForward
				p.pause()
				return p, nil
			}
			p.frame += frameDiff
			duration += p.movie.Frames[p.frame].CalcDuration(speed)
		}
		return p, tick(p.playCtx, duration, frameTickMsg{})
	case tea.KeyPressMsg:
		p.buttonsCache.Invalidate()
		switch {
		case key.Matches(msg, p.keymap.quit):
			return p, tea.Quit
		case p.hideControls:
			return p, nil
		case key.Matches(msg, p.keymap.left):
			if (p.selectedButton - 1).IsAButton() {
				p.selectedButton--
			}
		case key.Matches(msg, p.keymap.right):
			if (p.selectedButton + 1).IsAButton() {
				p.selectedButton++
			}
		case key.Matches(msg, p.keymap.choose):
			return p, chooseButton(p.selectedButton)
		case key.Matches(msg, p.keymap.home):
			p.selectedButton = 0
		case key.Matches(msg, p.keymap.end):
			opts := ButtonValues()
			p.selectedButton = Button(len(opts) - 1) //nolint:gosec
		case key.Matches(msg, p.keymap.help):
			p.help.ShowAll = !p.help.ShowAll
			p.helpCache.Invalidate()
		case key.Matches(msg, p.keymap.jumpPrev):
			var d time.Duration
			for d < 5*time.Second && p.frame > 0 {
				p.frame--
				d += p.movie.Frames[p.frame].Duration
			}
			if p.isPlaying() {
				return p, p.play()
			}
		case key.Matches(msg, p.keymap.jumpNext):
			var d time.Duration
			for d < 5*time.Second && p.frame < len(p.movie.Frames)-1 {
				p.frame++
				d += p.movie.Frames[p.frame].Duration
			}
			if p.isPlaying() {
				return p, p.play()
			}
		case key.Matches(msg, p.keymap.stepPrev):
			if !p.isPlaying() && p.frame > 0 {
				p.frame--
				return p, nil
			}
		case key.Matches(msg, p.keymap.stepNext):
			if !p.isPlaying() && p.frame < len(p.movie.Frames)-1 {
				p.frame++
				return p, nil
			}
		case key.Matches(msg, p.keymap.jumps...):
			for i, binding := range p.keymap.jumps {
				if key.Matches(msg, binding) {
					p.frame = p.movie.Sections[i*len(p.movie.Sections)/10]
					if p.isPlaying() {
						return p, p.play()
					}
				}
			}
		}
	case Button:
		p.buttonsCache.Invalidate()
		switch msg {
		case ButtonPlayPause:
			if p.isPlaying() {
				p.pause()
				return p, nil
			}
			return p, p.play()
		default:
			p.activeButton = msg
			p.speed = msg.Speed()
		}
		p.pause()
		return p, p.play()
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return p, nil
		}
		if p.seek(msg) && p.isPlaying() {
			return p, p.play()
		}

		for _, opt := range ButtonValues() {
			if p.zone.Get(opt.String()).InBounds(msg) {
				p.selectedButton = opt
				return p, chooseButton(p.selectedButton)
			}
		}

		if p.zone.Get("help").InBounds(msg) {
			p.help.ShowAll = !p.help.ShowAll
			p.helpCache.Invalidate()
		}
	case tea.MouseMotionMsg:
		if msg.Button != tea.MouseLeft {
			return p, nil
		}
		if p.seek(msg) && p.isPlaying() {
			return p, p.play()
		}
	case tea.ColorProfileMsg:
		p.profile = msg.Profile
		p.updateStyles()
	case tea.BackgroundColorMsg:
		p.isDark = msg.IsDark()
		p.hasBackground = true
		p.updateStyles()
	case tea.WindowSizeMsg:
		p.termWidth = msg.Width
		p.termHeight = msg.Height
	}
	return p, nil
}

func (p *Player) seek(msg tea.MouseMsg) bool {
	progress := p.zone.Get("progress")
	if !progress.InBounds(msg) {
		return false
	}
	x, _ := progress.Pos(msg)
	p.frame = p.movie.Sections[max(x-1, 0)]
	return true
}

func (p *Player) updateStyles() {
	p.styles = NewStyles(p.movie, p.hideControls, p.profile, p.isDark, p.hasBackground)
	p.help.Styles = newHelpStyles(p.isDark)
	p.buttonsCache.Invalidate()
	p.helpCache.Invalidate()
}

func (p *Player) render() string {
	parts := make([]string, 0, 5)
	parts = append(parts,
		p.styles.Screen.Render(p.movie.Frames[p.frame].Data),
	)
	if !p.hideControls {
		parts = append(parts,
			p.zone.Mark("progress", p.styles.Progress.Render(p.movie.Frames[p.frame].Progress)),
			p.buttonsCache.String(),
			p.helpCache.String(),
		)
	}

	content := lipgloss.JoinVertical(lipgloss.Center, parts...)

	if p.termWidth > 0 && p.termHeight > 0 {
		if excess := lipgloss.Height(content) - p.termHeight; excess > 0 && p.altScreen {
			content = strings.SplitN(content, "\n", excess+1)[excess]
		}
		left := max(p.termWidth/2-p.movie.Width/2-1, 0)
		top := max((p.termHeight-lipgloss.Height(content)+1)/2, 0)
		indent := strings.Repeat(" ", left)
		content = strings.Repeat("\n", top) + indent + strings.ReplaceAll(content, "\n", "\n"+indent)
	}
	return p.zone.Scan(content)
}

func (p *Player) View() tea.View {
	v := tea.NewView(p.render())
	v.AltScreen = p.altScreen
	if p.mouseEnabled {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

func (p *Player) ButtonsView() string {
	opts := ButtonValues()
	btns := make([]string, 0, len(opts))
	isPlaying := p.isPlaying()
	for _, btn := range opts {
		var rendered string
		switch btn {
		case p.selectedButton:
			rendered = p.styles.Selected.Render(btn.DynamicString(isPlaying))
		case p.activeButton:
			rendered = p.styles.Active.Render(btn.DynamicString(isPlaying))
		default:
			rendered = p.styles.Buttons.Render(btn.DynamicString(isPlaying))
		}
		btns = append(btns, p.zone.Mark(btn.String(), rendered))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, btns...)
}

func (p *Player) HelpView() string {
	return p.zone.Mark("help", p.help.View(p.keymap))
}

func (p *Player) pause() {
	p.buttonsCache.Invalidate()
	p.clearTimeouts()
}

func (p *Player) play() tea.Cmd {
	p.buttonsCache.Invalidate()
	p.clearTimeouts()
	p.playCtx, p.playCancel = context.WithCancel(context.Background())
	return func() tea.Msg {
		return frameTickMsg{}
	}
}

func (p *Player) isPlaying() bool {
	return p.playCtx.Err() == nil
}

func (p *Player) clearTimeouts() {
	if p.playCancel != nil {
		p.playCancel()
	}
}

func (p *Player) Close() {
	p.log = p.log.With("duration", time.Since(p.start).Truncate(100*time.Millisecond))
	if p.frame >= len(p.movie.Frames)-1 {
		p.log.Info("Finished movie")
	} else {
		p.log.Info("Disconnected early")
	}
	p.clearTimeouts()
	p.zone.Close()
}
