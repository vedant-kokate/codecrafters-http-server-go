package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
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
				contentEncoding := ""
				for _, encoding := range strings.Split(requestHeaders.Get("Accept-Encoding"), ",") {
					if strings.EqualFold(strings.TrimSpace(encoding), "gzip") {
						contentEncoding = "gzip"
						break
					}
				}
				response = []byte(plainTextResponseWithEncoding(body, contentEncoding))
			case strings.HasPrefix(requestURI.Path, "/files/"):
				filename := strings.TrimPrefix(requestURI.Path, "/files/")
				if requestParts[0] == "POST" {
					contentLength, err := strconv.Atoi(requestHeaders.Get("Content-Length"))
					if err != nil || contentLength < 0 || !filepath.IsLocal(filename) {
						response = []byte("HTTP/1.1 400 Bad Request\r\n\r\n")
					} else {
						body := make([]byte, contentLength)
						if _, err := io.ReadFull(reader, body); err != nil {
							response = []byte("HTTP/1.1 400 Bad Request\r\n\r\n")
						} else if err := os.WriteFile(filepath.Join(directory, filename), body, 0644); err != nil {
							response = []byte("HTTP/1.1 500 Internal Server Error\r\n\r\n")
						} else {
							response = []byte("HTTP/1.1 201 Created\r\n\r\n")
						}
					}
				} else {
					response = fileResponse(directory, filename)
				}
			}
		}
	}

	if _, err := conn.Write(response); err != nil {
		fmt.Println("Error writing response: ", err.Error())
	}
}

func plainTextResponse(body string) string {
	return plainTextResponseWithEncoding(body, "")
}

func plainTextResponseWithEncoding(body, contentEncoding string) string {
	encodingHeader := ""
	if contentEncoding != "" {
		encodingHeader = fmt.Sprintf("Content-Encoding: %s\r\n", contentEncoding)
	}
	return fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n%sContent-Length: %d\r\n\r\n%s", encodingHeader, len(body), body)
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
