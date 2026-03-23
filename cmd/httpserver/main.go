package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/alinsimion/httpfromtcp/internal/headers"
	"github.com/alinsimion/httpfromtcp/internal/request"
	"github.com/alinsimion/httpfromtcp/internal/response"
	"github.com/alinsimion/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) *server.HandlerError {

		var tempString []byte
		tempHeaders := response.GetDefaultHeaders(len(tempString))
		if strings.HasPrefix(req.RequestLine.RequestTarget, "/video") {
			w.WriteStatusLine(response.StatusCodeSuccess)

			tempHeaders.SetSingle("Content-type", "video/mp4")

			w.WriteHeaders(tempHeaders)

			fileBytes, err := os.ReadFile("../../assets/vim.mp4")

			tempHeaders.SetSingle("Content-length", fmt.Sprintf("%d", len(fileBytes)))

			if err != nil {
				fmt.Println("Error while reading file", err.Error())
				return &server.HandlerError{
					StatusCode: 400,
					Message:    fmt.Sprintf("Error while reading file %s", err.Error()),
				}
			}

			no, err := w.WriteBody(fileBytes)
			fmt.Println("Written ", no, "bytes")
			if err != nil {
				fmt.Println("Error while writinng file", err.Error())
				return &server.HandlerError{
					StatusCode: 400,
					Message:    fmt.Sprintf("Error while writinng file %s", err.Error()),
				}
			}

			w.WriteTrailers(headers.NewHeaders())

		} else if strings.HasPrefix(req.RequestLine.RequestTarget, "/yourproblem") {

			tempString = []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)
			w.WriteStatusLine(response.StatusCodeBadRequest)
			tempHeaders.SetSingle("Content-Type", "text/html")
			w.WriteHeaders(tempHeaders)
			w.WriteBody(tempString)
		} else if strings.HasPrefix(req.RequestLine.RequestTarget, "/myproblem") {

			tempString = []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)
			w.WriteStatusLine(response.StatusCodeInternalServerError)
			tempHeaders.SetSingle("Content-Type", "text/html")
			w.WriteHeaders(tempHeaders)
			w.WriteBody(tempString)

		} else if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/stream") {
			streams := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/stream/")

			resp, _ := http.Get(fmt.Sprintf("http://httpbin.org/stream/%s", streams))

			w.WriteStatusLine(response.StatusCodeSuccess)
			delete(tempHeaders, "content-length")
			tempHeaders.Set("Transfer-Encoding", "chunked")
			w.WriteHeaders(tempHeaders)

			buf := make([]byte, 1024)

			for {
				n, err := resp.Body.Read(buf)

				if n > 0 {
					_, err2 := w.WriteChunkedBody(buf[:n])

					if err2 != nil {
						fmt.Println("Error writing:", err2.Error())
						break
					}
				}

				if err == io.EOF {
					break
				}

				if err != nil {
					fmt.Println("Read error:", err)
					break
				}
			}

			w.WriteChunkedBodyDone()

		} else if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/html") {

			resp, _ := http.Get("http://httpbin.org/html")

			w.WriteStatusLine(response.StatusCodeSuccess)
			delete(tempHeaders, "content-length")
			tempHeaders.Set("Transfer-Encoding", "chunked")
			tempHeaders.Set("Trailer", "X-Content-SHA256")
			tempHeaders.Set("Trailer", "X-Content-Length")
			w.WriteHeaders(tempHeaders)

			buf := make([]byte, 1024)

			var body []byte

			for {
				n, err := resp.Body.Read(buf)

				if n > 0 {
					_, err2 := w.WriteChunkedBody(buf[:n])
					body = append(body, buf[:n]...)

					if err2 != nil {
						fmt.Println("Error writing:", err2.Error())
						break
					}
				}

				if err == io.EOF {
					break
				}

				if err != nil {
					fmt.Println("Read error:", err)
					break
				}
			}

			tempHeaders.Set("Trailer", "X-Content-Length")

			myHash := sha256.Sum256(body)
			sha1_hash := hex.EncodeToString(myHash[:])

			tempHeaders2 := headers.NewHeaders()
			tempHeaders2.Set("X-Content-SHA256", fmt.Sprintf("%s", sha1_hash))
			tempHeaders2.Set("X-Content-Length", fmt.Sprintf("%d", len(body)))
			w.WriteChunkedBodyDone()
			w.WriteTrailers(tempHeaders2)

		} else {
			tempString = []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)
			w.WriteStatusLine(response.StatusCodeSuccess)
			tempHeaders.SetSingle("Content-Type", "text/html")
			w.WriteHeaders(tempHeaders)
			w.WriteBody(tempString)
		}

		return nil
	})
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
