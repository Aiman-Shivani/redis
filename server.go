package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	fmt.Println("Redis is running")

	listener, err := net.Listen("tcp", "0.0.0.0:6379")

	if err != nil {
		fmt.Print("Failed to bind port 6379")
		os.Exit(1)
	}

	for {
		connection, err := listener.Accept()
		if err != nil {

			fmt.Print("Error accepting connection", err.Error())
		}
		connection.Write([]byte("+PONG\r\n"))
	}

}
