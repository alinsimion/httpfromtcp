package main

import (
	"fmt"
	"net"

	"github.com/alinsimion/httpfromtcp/internal/request"
)

func main() {

	f, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println("Cant listen on port", err.Error())
	}

	defer f.Close()

	for {
		conn, err := f.Accept()
		if err != nil {
			fmt.Println("Some error with accepting the connection ", err.Error())
		}

		fmt.Println("[----] Connection has been accepted")

		req, err := request.RequestFromReader(conn)
		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)

		fmt.Println("Headers:")

		for name, value := range req.Headers {
			fmt.Printf("- %s: %s\n", name, value)
		}
		fmt.Println("Body:")
		fmt.Println(string(req.Body))

		fmt.Println("[----] Channel has been closed")

	}

}
