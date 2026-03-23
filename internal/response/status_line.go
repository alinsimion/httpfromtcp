package response

import (
	"fmt"
	"io"

	"github.com/alinsimion/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusCodeSuccess             StatusCode = 200
	StatusCodeBadRequest          StatusCode = 400
	StatusCodeInternalServerError StatusCode = 500

	WriteStatusLineState = iota
	WriteHeadersState
	WriteBodyState
	WriteTrailersState
)

func getStatusLine(statusCode StatusCode) []byte {
	reasonPhrase := ""
	switch statusCode {
	case StatusCodeSuccess:
		reasonPhrase = "OK"
	case StatusCodeBadRequest:
		reasonPhrase = "Bad Request"
	case StatusCodeInternalServerError:
		reasonPhrase = "Internal Server Error"
	}
	return []byte(fmt.Sprintf("HTTP/1.1 %d %s\r\n", statusCode, reasonPhrase))
}

type Writer struct {
	writer      io.Writer
	writerState int
}

func NewResponseWriter(writer io.Writer) *Writer {
	return &Writer{
		writer:      writer,
		writerState: WriteStatusLineState,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.writerState != WriteStatusLineState {
		return fmt.Errorf("Bad state, not writer statusline")
	}
	_, err := w.writer.Write(getStatusLine(statusCode))
	w.writerState = WriteHeadersState
	return err
}

func (w *Writer) WriteHeaders(h headers.Headers) error {
	if w.writerState != WriteHeadersState {
		return fmt.Errorf("Bad state, not writer headers")
	}
	for k, v := range h {
		_, err := w.writer.Write([]byte(fmt.Sprintf("%s: %s\r\n", k, v)))
		if err != nil {
			return err
		}
	}
	_, err := w.writer.Write([]byte("\r\n"))
	w.writerState = WriteBodyState
	return err

}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.writerState != WriteBodyState {
		return -1, fmt.Errorf("Bad state, not writer body")
	}
	n, err := w.writer.Write(p)

	return n, err
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.writerState != WriteBodyState {
		return -1, fmt.Errorf("Bad state, not writer body")
	}
	sizeBytes := []byte(fmt.Sprintf("%X\r\n", len(p)))

	n, err := w.writer.Write(sizeBytes)

	n2, _ := w.writer.Write(p)
	n3, _ := w.writer.Write([]byte("\r\n"))

	return n + n2 + n3, err
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	doneBytes := []byte("0\r\n")
	return w.writer.Write(doneBytes)
}

func (w *Writer) WriteTrailers(h headers.Headers) error {

	for k, v := range h {
		_, err := w.writer.Write([]byte(fmt.Sprintf("%s: %s\r\n", k, v)))
		if err != nil {
			return err
		}
	}
	_, err := w.writer.Write([]byte("\r\n"))
	return err
	// return nil
}
