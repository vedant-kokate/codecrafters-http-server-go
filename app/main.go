package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	directory := flag.String("directory", ".", "directory to serve files from")
	flag.Parse()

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
		go handleConnection(conn, *directory)
	}
}

func handleConnection(conn net.Conn, directory string) {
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

	response := []byte("HTTP/1.1 404 Not Found\r\n\r\n")
	requestParts := strings.Fields(requestLine)
	if len(requestParts) == 3 {
		requestURI, err := url.ParseRequestURI(requestParts[1])
		if err == nil {
			switch {
			case requestURI.Path == "/":
				response = []byte("HTTP/1.1 200 OK\r\n\r\n")
			case requestURI.Path == "/user-agent":
				response = []byte(plainTextResponse(requestHeaders.Get("User-Agent")))
			case strings.HasPrefix(requestURI.Path, "/echo/"):
				body := strings.TrimPrefix(requestURI.Path, "/echo/")
				response = []byte(plainTextResponse(body))
			case strings.HasPrefix(requestURI.Path, "/files/"):
				filename := strings.TrimPrefix(requestURI.Path, "/files/")
				response = fileResponse(directory, filename)
			}
		}
	}

	if _, err := conn.Write(response); err != nil {
		fmt.Println("Error writing response: ", err.Error())
	}
}

func plainTextResponse(body string) string {
	return fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
}

func fileResponse(directory, filename string) []byte {
	if !filepath.IsLocal(filename) {
		return []byte("HTTP/1.1 404 Not Found\r\n\r\n")
	}

	contents, err := os.ReadFile(filepath.Join(directory, filename))
	if err != nil {
		return []byte("HTTP/1.1 404 Not Found\r\n\r\n")
	}

	header := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n", len(contents))
	return append([]byte(header), contents...)
}
