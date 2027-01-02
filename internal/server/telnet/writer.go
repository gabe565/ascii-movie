package telnet

import (
	"bytes"
	"io"
)

type NewlineWriter struct {
	io.Writer
}

func (w NewlineWriter) Write(p []byte) (int, error) {
	if _, err := w.Writer.Write(bytes.ReplaceAll(p, []byte("\n"), []byte("\r\n"))); err != nil {
		return 0, err
	}
	return len(p), nil
}
