package Server

import (
	"GoHTTP/Parser"
	"errors"
	"fmt"
	"io"
	"net"
)

func connectionDecoder(connection net.Conn) ([]byte, error) {
	data := make([]byte, 1500)
	byteCount, err := connection.Read(data)

	if err != io.EOF && err != nil {
		return data, err
	}

	if err == io.EOF {
		return data, errors.New("Connection closed by client")
	}

	if byteCount < 26 {
		return data, errors.New("Invalid Request: Too Small")
	}

	fmt.Println("Request read")
	return data, nil
}

func handleRequest(connection net.Conn) {
	var request Parser.HttpRequest
	var err error = nil

	decoded, err := connectionDecoder(connection)
	if err != nil {
		fmt.Printf("Process Connection connectionDecoder() Error: %v\n", err)
		return
	}

	request, err = Parser.ParseRequest(decoded)
	if err != nil {
		fmt.Printf("Process Connection ParseRequest() Error: %v\n", err)
		return
	}

	responseBytes, err := processRequest(request)
	if err != nil {
		fmt.Printf("Process Connection processRequest() Error: %v\n", err)
		return
	}

	err = sendResponse(responseBytes, connection)
	if err != nil {
		fmt.Printf("Process Connection sendResponse() Error: %v\n", err)
		return
	}
	fmt.Println("Responded successfully!")

	defer fmt.Println("Closed connection")
	defer connection.Close()
}

func processRequest(request Parser.HttpRequest) ([]byte, error) {
	var response Parser.HttpResponse
	var err error

	response, err = Parser.CreateResponse(request)

	if err != nil {
		return nil, err
	}

	responseBytes := Parser.TransformResponse(response)

	return responseBytes, nil
}

func sendResponse(responseBytes []byte, connection net.Conn) error {
	if len(responseBytes) < 17 {
		return errors.New("Could Not Send Response: Invalid Size")
	}

	written, err := connection.Write(responseBytes)
	if err != nil {
		return err
	}

	if written < len(responseBytes) {
		return errors.New("Response interrupted while sending or incomplete")
	}

	return nil
}