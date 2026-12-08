package main

import (
	"bufio"
	"fmt"
	"net"
	"net/textproto"
	"net/url"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	requestLine, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	requestHeaders, err := textproto.NewReader(reader).ReadMIMEHeader()
	if err != nil {
		return
	}

	response := "HTTP/1.1 404 Not Found\r\n\r\n"
	requestParts := strings.Fields(requestLine)
	if len(requestParts) == 3 {
		requestURI, err := url.ParseRequestURI(requestParts[1])
		if err == nil {
			switch {
			case requestURI.Path == "/":
				response = "HTTP/1.1 200 OK\r\n\r\n"
			case requestURI.Path == "/user-agent":
				response = plainTextResponse(requestHeaders.Get("User-Agent"))
			case strings.HasPrefix(requestURI.Path, "/echo/"):
				body := strings.TrimPrefix(requestURI.Path, "/echo/")
				response = plainTextResponse(body)
			}
		}
	}

	if _, err := conn.Write([]byte(response)); err != nil {
		fmt.Println("Error writing response: ", err.Error())
	}
}

func plainTextResponse(body string) string {
	return fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
}
