package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Print("Error connecting to server")
		os.Exit(1)
	}
	defer conn.Close()
	fmt.Println("Connected to server")

	buffer := make([]byte, 1024)
	numberOfBytes, err := conn.Read(buffer)
	if err != nil {
		fmt.Print("Error reading from server")
		os.Exit(1)
	}
	fmt.Println(string(buffer[:numberOfBytes]))
	fmt.Println("Done")
}
