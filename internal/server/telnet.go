package server

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"gabe565.com/ascii-movie/internal/config"
	"gabe565.com/ascii-movie/internal/movie"
	"gabe565.com/ascii-movie/internal/player"
	"gabe565.com/ascii-movie/internal/server/idleconn"
	"gabe565.com/ascii-movie/internal/server/telnet"
	"gabe565.com/ascii-movie/internal/util"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
)

type TelnetServer struct {
	Server
}

func NewTelnet(conf *config.Config, info *Info) TelnetServer {
	return TelnetServer{Server: NewServer(conf, config.FlagPrefixTelnet, info)}
}

func (s *TelnetServer) Listen(ctx context.Context, m *movie.Movie) error {
	s.Log.Info("Starting telnet server", "address", s.conf.Telnet.Address)

	conf := net.ListenConfig{}
	listen, err := conf.Listen(ctx, "tcp", s.conf.Telnet.Address)
	if err != nil {
		return err
	}
	defer func(listen net.Listener) {
		_ = listen.Close()
	}(listen)

	var serveGroup sync.WaitGroup
	serveCtx, serveCancel := context.WithCancel(context.Background())
	defer serveCancel()

	go func() {
		s.Info.telnetListeners++
		defer func() {
			s.Info.telnetListeners--
		}()

		for {
			conn, err := listen.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					s.Log.Error("Failed to accept connection", "error", err)
					continue
				}
			}

			serveGroup.Add(1)
			go func() {
				defer serveGroup.Done()
				ctx, cancel := context.WithCancel(serveCtx)
				conn = idleconn.New(conn, s.conf.IdleTimeout, s.conf.MaxTimeout, cancel)
				s.Handler(ctx, conn, m)
			}()
		}
	}()

	<-ctx.Done()
	s.Log.Info("Stopping Telnet server")
	defer s.Log.Info("Stopped Telnet server")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	go func() {
		serveCancel()
		serveGroup.Wait()
		shutdownCancel()
	}()
	<-shutdownCtx.Done()

	return listen.Close()
}

func (s *TelnetServer) Handler(ctx context.Context, conn net.Conn, m *movie.Movie) {
	defer func(conn net.Conn) {
		_ = conn.Close()
	}(conn)

	remoteIP := RemoteIP(conn.RemoteAddr())
	logger := s.Log.With("remoteIP", remoteIP)

	id, err := s.Info.StreamConnect("telnet", remoteIP)
	if err != nil {
		logger.Error("Failed to begin stream", "error", err)
		_, _ = conn.Write([]byte(ErrorText(err) + "\n"))
		return
	}
	defer s.Info.StreamDisconnect(id)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	in, term, sizeCh, errCh := telnet.Proxy(conn)
	defer func() {
		_ = in.Close()
	}()

	isTerminal := term != ""
	profile := colorprofile.ANSI256
	width, height := max(defaultWidth, m.Width+2), defaultHeight
	if isTerminal {
		profile = util.Profile(term)
		select {
		case s, ok := <-sizeCh:
			if ok {
				width, height = int(s.Width), int(s.Height)
			}
		case <-time.After(250 * time.Millisecond):
		}
	}

	width, height = clampSize(width, height)

	p := player.NewPlayer(m,
		player.WithLogger(logger),
		player.WithHideControls(s.conf.NoControls),
		player.WithAltScreen(isTerminal),
		player.WithMouse(isTerminal),
	)
	defer p.Close()

	opts := []tea.ProgramOption{
		tea.WithContext(ctx),
		tea.WithOutput(telnet.NewlineWriter{Writer: conn}),
		tea.WithEnvironment([]string{"TERM=" + term}),
		tea.WithWindowSize(width, height),
		tea.WithFilter(filterMsg),
		tea.WithColorProfile(profile),
		tea.WithFPS(30),
	}
	if isTerminal {
		opts = append(opts, tea.WithInput(in))
	} else {
		// Keyboard protocols and terminal queries would break netcat-like clients, including Ctrl+C
		opts = append(opts, tea.WithInput(nil))
	}
	program := tea.NewProgram(p, opts...)
	if !isTerminal {
		go forwardKeys(ctx, program, in)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-errCh:
				if err != nil && !errors.Is(err, io.EOF) {
					logger.Debug("Telnet proxy stopped", "error", err)
				}
				cancel()
			case info, ok := <-sizeCh:
				if !ok {
					sizeCh = nil
					continue
				}
				program.Send(tea.WindowSizeMsg{
					Width:  int(info.Width),
					Height: int(info.Height),
				})
			}
		}
	}()

	if _, err := program.Run(); err != nil && !errors.Is(err, tea.ErrProgramKilled) {
		if ctx.Err() != nil || isDisconnect(err) {
			logger.Debug("Client disconnected", "error", err)
		} else {
			logger.Error("Program failed", "error", err)
		}
	}

	// p.Kill() will force kill the program if it's still running,
	// and restore the terminal to its original state in case of a
	// tui crash
	program.Kill()
}

func isDisconnect(err error) bool {
	return errors.Is(err, net.ErrClosed) || errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET)
}

func forwardKeys(ctx context.Context, program *tea.Program, r io.Reader) {
	events := make(chan uv.Event)
	go func() {
		defer close(events)
		_ = uv.NewTerminalReader(r, "").StreamEvents(ctx, events)
	}()
	for event := range events {
		if key, ok := event.(uv.KeyPressEvent); ok {
			program.Send(tea.KeyPressMsg(key))
		}
	}
}
