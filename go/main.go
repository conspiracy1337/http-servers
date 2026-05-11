package main

import (
	"GoHTTP/Server"
	"GoHTTP/Util"
	"fmt"
)

func main() {
	fmt.Printf("HTTP server started at %s\n", Util.GetCurrentTime())

	Server.StartServer()

	defer fmt.Printf("HTTP server shut down at %s\n", Util.GetCurrentTime())
}