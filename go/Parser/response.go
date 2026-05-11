package Parser

import (
	"GoHTTP/File"
	"GoHTTP/Util"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

func CreateResponse(request HttpRequest) (HttpResponse, error) {
	var response HttpResponse
	response.protocol = "HTTP/1.1"
	response.date = Util.GetHTTPDate(time.Now())
	response.server = "cns' proprietary golang http server"

	err := validateHeaders(request)
	if err != nil {
		response.code = 400
		response.status = "Bad Request"
		return response, err
	}

	contentType, err := getMimeType(request.ext)
	if err != nil {
		response.code = 415
		response.status = "Unsupported Media Type"
		return response, err
	}

	file, modified, size, err := File.GetFile(request.dest)
	if err != nil {
		response.code = 404
		response.status = "Not Found"
		return response, err
	}

	response.code = 200
	response.status = "OK"
	response.modified = modified
	response.length = size
	response.ctype = contentType
	response.connection = "keep-alive"
	response.body = file

	return response, nil
}

func validateHeaders(request HttpRequest) error {
	if request.verb != "GET" {
		return errors.New("Invalid HTTP Request Method: Must be GET")
	}

	if request.protocol != "HTTP/1.1" {
		return errors.New("Invalid Parser: Must be HTTP/1.1")
	}

	for _, v := range request.dest {
		if v == ".." || v == "%2e%2e" {
			return errors.New("Illegal Destination: Path-Traversals are forbidden!")
		}
	}

	if request.host == "" {
		return errors.New("Hostname is missing")
	}

	localhost := strings.Split(request.host, ":") // Check if localhost, skips further checks
	if localhost[0] == "localhost" {
		return nil
	}

	if len(strings.Split(request.host, ".")) == 1 { // Check if host has no "."
		return errors.New("Hostname is malformed")
	}

	if slices.Contains(DOMAINS, request.host) {
		return errors.New("Illegal Hostname: Domain is not allowed")
	}

	return nil
}

func getMimeType(extension string) (string, error) {
	mime, valid := MIMETYPES[extension]
	if !valid {
		return mime, errors.New("Invalid Media Type")
	}
	return mime, nil
}

func TransformResponse(response HttpResponse) []byte {
	var responseBytes []byte
	CRLF := "\r\n"

	responseString := strings.Builder{}
	firstLine := fmt.Sprintf("%s %d %s", response.protocol, response.code, response.status)
	length := strconv.FormatInt(response.length, 10)

	responseString.WriteString(firstLine + CRLF)
	responseString.WriteString(response.date + CRLF)
	responseString.WriteString(response.server + CRLF)
	responseString.WriteString(response.modified + CRLF)
	responseString.WriteString(length + CRLF)
	responseString.WriteString(response.ctype + CRLF)
	responseString.WriteString(response.connection + CRLF)
	responseString.WriteString(CRLF)

	responseBytes = []byte(responseString.String())
	responseBytes = append(responseBytes, response.body...)
	responseBytes = append(responseBytes, []byte(CRLF)...)

	return responseBytes
}