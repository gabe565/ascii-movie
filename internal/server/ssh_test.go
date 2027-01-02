package server

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type errWriter struct{ err error }

func (w errWriter) Write([]byte) (int, error) { return 0, w.err }

func Test_sshWriter(t *testing.T) {
	n, err := sshWriter{errWriter{io.EOF}}.Write([]byte("abc"))
	require.NoError(t, err)
	assert.Equal(t, 3, n)

	_, err = sshWriter{errWriter{io.ErrShortWrite}}.Write([]byte("abc"))
	require.ErrorIs(t, err, io.ErrShortWrite)
}
