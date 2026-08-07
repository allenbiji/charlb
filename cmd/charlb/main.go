package main

import (
	"fmt"
	"net"
)

func main() {

	ln, err := net.Listen("tcp", ":9080")
	if err != nil {
		fmt.Println("There was an error")
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go handleConn(&conn)
	}
}

func handleConn(conn *net.Conn) {
	fmt.Println("Connection accepted")
}
