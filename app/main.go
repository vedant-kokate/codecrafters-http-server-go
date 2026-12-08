package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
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
	for {
		requestLine, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		requestHeaders, err := textproto.NewReader(reader).ReadMIMEHeader()
		if err != nil {
			return
		}

		response := responseForRequest(reader, directory, requestLine, requestHeaders)
		closeConnection := false
		for _, token := range strings.Split(requestHeaders.Get("Connection"), ",") {
			if strings.EqualFold(strings.TrimSpace(token), "close") {
				closeConnection = true
				break
			}
		}
		if closeConnection {
			response = addConnectionCloseHeader(response)
		}

		if _, err := conn.Write(response); err != nil {
			fmt.Println("Error writing response: ", err.Error())
			return
		}
		if closeConnection {
			return
		}
	}
}

func addConnectionCloseHeader(response []byte) []byte {
	separator := []byte("\r\n\r\n")
	headerEnd := bytes.Index(response, separator)
	if headerEnd < 0 {
		return response
	}

	updated := make([]byte, 0, len(response)+32)
	updated = append(updated, response[:headerEnd]...)
	updated = append(updated, []byte("\r\nConnection: close\r\n\r\n")...)
	updated = append(updated, response[headerEnd+len(separator):]...)
	return updated
}

func responseForRequest(reader *bufio.Reader, directory, requestLine string, requestHeaders textproto.MIMEHeader) []byte {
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
				acceptsGzip := false
				for _, encoding := range strings.Split(requestHeaders.Get("Accept-Encoding"), ",") {
					if strings.EqualFold(strings.TrimSpace(encoding), "gzip") {
						acceptsGzip = true
						break
					}
				}
				if acceptsGzip {
					response = gzipResponse(body)
				} else {
					response = []byte(plainTextResponse(body))
				}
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
	return response
}

func plainTextResponse(body string) string {
	return fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
}

func gzipResponse(body string) []byte {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	writer.Header.OS = 3
	if _, err := writer.Write([]byte(body)); err != nil {
		return []byte("HTTP/1.1 500 Internal Server Error\r\n\r\n")
	}
	if err := writer.Close(); err != nil {
		return []byte("HTTP/1.1 500 Internal Server Error\r\n\r\n")
	}

	header := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Encoding: gzip\r\nContent-Length: %d\r\n\r\n", compressed.Len())
	return append([]byte(header), compressed.Bytes()...)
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
