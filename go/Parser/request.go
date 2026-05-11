package Parser

import "strings"

func ParseRequest(decoded []byte) (HttpRequest, error) {
	var request HttpRequest
	requestString := string(decoded)
	headers := strings.Split(requestString, "\r\n")

	err := setRequestInfo(&request, headers[0])
	if err != nil {
		return request, err
	}

	setRequestHeaders(&request, headers)

	return request, nil
}

func setRequestInfo(request *HttpRequest, header string) error {
	firstLine := strings.Split(header, " ")

	verb := firstLine[0]
	protocol := firstLine[2]

	destination := strings.TrimLeft(firstLine[1], "/") // Trim leading / from destination, /index.html -> index.html

	if destination == "" { // "GET /" redirects to index.html
		destination = "index.html"
	}

	pathArray := strings.Split(destination, "/") // Split destination into array, images/backgrounds/bg.png -> ["images", "backgrounds", "bg.png"]

	request.verb = verb
	request.protocol = protocol
	request.dest = pathArray
	request.ext = handleExtension(pathArray)

	return nil
}

func handleExtension(pathArray []string) string {
	last := len(pathArray) - 1
	fileName := (pathArray)[last]
	parts := strings.Split(fileName, ".")

	if len(parts) == 1 { // 1 = No Extension
		(pathArray)[last] = parts[0] + ".html"
		return "html"
	}

	ext := len(parts) - 1
	return parts[ext]
}

func setRequestHeaders(request *HttpRequest, headers []string) {
	for _, line := range headers[1:] {
		header := strings.SplitN(line, ":", 2)

		if len(header) == 1 { // Skip malformed headers (without ":")
			continue
		}

		key := header[0]
		value := strings.TrimLeft(header[1], " ") // Remove leading space

		if key == "Host" {
			request.host = value
		}

		if key == "Accept-Language" {
			request.language = value
		}

		if key == "Connection" {
			request.connection = value
		}
	}
}