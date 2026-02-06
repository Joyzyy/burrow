package main

import (
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:5432"))
	if err != nil {
		panic("Failed to bind to port 5432")
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Got error while accepting connection %s", err.Error())
			continue
		}

		fmt.Println(conn)
	}
}
