package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	ipAddr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		fmt.Println("Error while resolving IP Addr", err.Error())
		return
	}

	conn, err := net.DialUDP("udp", nil, ipAddr)
	if err != nil {
		fmt.Println("Error with connecting to udp", err.Error())
		return
	}

	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println(">")

		line, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Could not read line ", err.Error())
			return
		}

		bs := []byte(line)

		_, err = conn.Write(bs)

		if err != nil {
			fmt.Println("Could not write bs to conn ", err.Error())
			return
		}
	}
}
