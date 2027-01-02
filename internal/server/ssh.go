package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/bubbletea"
	"gabe565.com/ascii-movie/internal/config"
	"gabe565.com/ascii-movie/internal/movie"
	"gabe565.com/ascii-movie/internal/player"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/sync/errgroup"
)

type SSHServer struct {
	Server
}

func NewSSH(conf *config.Config, info *Info) SSHServer {
	server := SSHServer{
		Server: NewServer(conf, config.FlagPrefixSSH, info),
	}
	if len(server.conf.SSH.HostKeyPath) == 0 && len(server.conf.SSH.HostKeyPEM) == 0 {
		server.conf.SSH.HostKeyPath = []string{"$HOME/.ssh/ascii_movie_ed25519", "$HOME/.ssh/ascii_movie_rsa"}
	}

	return server
}

func (s *SSHServer) Listen(ctx context.Context, m *movie.Movie) error {
	s.Log.Info("Starting SSH server", "address", s.conf.SSH.Address)

	sshOptions := []ssh.Option{
		wish.WithAddress(s.conf.SSH.Address),
		wish.WithIdleTimeout(s.conf.IdleTimeout),
		wish.WithMaxTimeout(s.conf.MaxTimeout),
		wish.WithMiddleware(
			bubbletea.MiddlewareWithProgramHandler(s.Handler(m)),
			s.TrackStream,
		),
	}

	for _, pem := range s.conf.SSH.HostKeyPEM {
		sshOptions = append(sshOptions, wish.WithHostKeyPEM([]byte(pem)))
	}

	for _, path := range s.conf.SSH.HostKeyPath {
		if strings.Contains(path, "$HOME") {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			path = strings.ReplaceAll(path, "$HOME", home)
		}
		sshOptions = append(sshOptions, wish.WithHostKeyPath(path))
	}

	server, err := wish.NewServer(sshOptions...)
	if err != nil {
		return err
	}

	for _, signer := range server.HostSigners {
		s.Log.Debug("Using host key",
			"type", signer.PublicKey().Type(),
			"fingerprint", gossh.FingerprintSHA256(signer.PublicKey()),
		)
	}

	group, ctx := errgroup.WithContext(ctx)

	group.Go(func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		s.Info.sshListeners++
		defer func() {
			s.Info.sshListeners--
		}()

		if err = server.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			return fmt.Errorf("failed to start server: %w", err)
		}
		return nil
	})

	group.Go(func() error {
		<-ctx.Done()
		s.Log.Info("Stopping SSH server")
		defer s.Log.Info("Stopped SSH server")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		return server.Shutdown(shutdownCtx)
	})

	return group.Wait()
}

func (s *SSHServer) Handler(m *movie.Movie) bubbletea.ProgramHandler {
	return func(session ssh.Session) *tea.Program {
		remoteIP := RemoteIP(session.RemoteAddr())
		logger := s.Log.With(
			"remoteIP", remoteIP,
			"user", session.User(),
		)

		p := player.NewPlayer(m,
			player.WithLogger(logger),
			player.WithHideControls(s.conf.NoControls),
		)
		go func() {
			<-session.Context().Done()
			p.Close()
		}()
		pty, _, _ := session.Pty()
		width, height := clampSize(pty.Window.Width, pty.Window.Height)
		return tea.NewProgram(p, append(bubbletea.MakeOptions(session),
			tea.WithOutput(sshWriter{session}),
			tea.WithFPS(30),
			tea.WithWindowSize(width, height),
			tea.WithFilter(filterMsg),
		)...)
	}
}

type sshWriter struct {
	io.Writer
}

func (w sshWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if errors.Is(err, io.EOF) {
		return len(p), nil
	}
	return n, err
}

func (s *SSHServer) TrackStream(handler ssh.Handler) ssh.Handler {
	return func(session ssh.Session) {
		remoteIP := RemoteIP(session.RemoteAddr())
		id, err := s.Info.StreamConnect("ssh", remoteIP)
		if err != nil {
			s.Log.Error("Failed to begin stream",
				"remoteIP", remoteIP,
				"user", session.User(),
			)
			_, _ = session.Write([]byte(ErrorText(err) + "\n"))
			return
		}
		defer s.Info.StreamDisconnect(id)
		handler(session)
	}
}
