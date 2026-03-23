package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync/atomic"

	"github.com/alinsimion/httpfromtcp/internal/headers"
	"github.com/alinsimion/httpfromtcp/internal/request"
	"github.com/alinsimion/httpfromtcp/internal/response"
)

type Response struct {
	StatusCode int
	Status     string
	Version    string

	headers headers.Headers
}

func NewResponse() Response {
	return Response{
		StatusCode: 200,
		Status:     "OK",
		Version:    "HTTP/1.1",
	}
}

func (r Response) String() string {
	tempString := fmt.Sprintf("%s %d %s", r.Version, r.StatusCode, r.Status)

	for k, v := range r.headers {
		tempString += fmt.Sprintf("\n %s:%s", k, v)
	}

	return tempString

}

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, req *request.Request) *HandlerError

func (he HandlerError) Write(w io.Writer) {
	// response.WriteStatusLine(w, he.StatusCode)
	// messageBytes := []byte(he.Message)
	// headers := response.GetDefaultHeaders(len(messageBytes))
	// response.WriteHeaders(w, headers)
	// w.Write(messageBytes)
}

type Server struct {
	isClosed atomic.Bool

	Listener net.Listener
	handler  Handler
}

func Serve(port int, h Handler) (*Server, error) {

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatal(err)
	}

	newServer := &Server{
		Listener: l,
		handler:  h,
	}

	go func() {
		newServer.listen()
	}()

	return newServer, nil
}

func (s *Server) Close() error {
	s.isClosed.Store(true)
	s.Listener.Close()
	return nil
}

func (s *Server) listen() {
	for {

		if s.isClosed.Load() {
			continue
		}

		conn, err := s.Listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go s.handle(conn)

	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	reqs, err := request.RequestFromReader(conn)
	if err != nil {
		hErr := &HandlerError{
			StatusCode: response.StatusCodeBadRequest,
			Message:    err.Error(),
		}
		hErr.Write(conn)
		return
	}

	writer := response.NewResponseWriter(conn)

	_ = s.handler(writer, reqs)

	// 	if myError != nil {
	// 		myError.Write(conn)
	// 		return
	// 	}

	// 	b := buf.Bytes()
	// 	response.WriteStatusLine(conn, response.StatusCodeSuccess)
	// 	headers := response.GetDefaultHeaders(len(b))
	// 	response.WriteHeaders(conn, headers)
	// 	conn.Write(b)

}
