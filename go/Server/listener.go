package Server

import (
	"GoHTTP/Parser"
	"GoHTTP/Util"
	"fmt"
	"net"
	"strconv"
)

func StartServer() {
	listener := startListener()
	connectionsChannel := make(chan net.Conn)
	go listenForConnections(listener, connectionsChannel)

	for connection := range connectionsChannel {
		go handleRequest(connection)
	}
}

func startListener() net.Listener {
	addr := Parser.Address + ":" + strconv.Itoa(Parser.Port)
	listener, err := net.Listen("tcp", addr)

	if err != nil {
		fmt.Printf("net.Listen Error: %v\n", err)
	}

	fmt.Printf("Listener started on port: %d\n", Parser.Port)
	return listener
}

func listenForConnections(listener net.Listener, channel chan net.Conn) {
	for {
		connection, err := listener.Accept()
		if err != nil {
			fmt.Printf("listener.Accept() Error: %v\n", err)
		}

		fmt.Printf("Connection accepted at %s\n", Util.GetCurrentTime())
		channel <- connection
	}
}