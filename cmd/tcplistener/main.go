package main

import (
	"bytes"
	"fmt"
	"http-server/internal/request"
	"io"
	"log"
	"net"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)
		defer f.Close()

		var str string
		buff := make([]byte, 8)

		for {
			n, err := f.Read(buff)
			if err == io.EOF {
				if str != "" {
					out <- str
				}
				break
			}

			if err != nil {
				return
			}

			data := buff[:n]

			for {
				i := bytes.IndexByte(data, '\n')
				if i == -1 {
					str += string(data)
					break
				}

				str += string(data[:i])
				out <- str
				str = ""
				data = data[i+1:]
			}
		}
	}()

	return out
}
func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
	r,err := request.RequestFromReader(conn)
	if err != nil{
		fmt.Print(err)
		continue
	}
	fmt.Println("Request line:")
	fmt.Printf("- Method: %s\n",r.RequestLine.Method)
	fmt.Printf("- Method: %s\n",r.RequestLine.RequestTarget)
	fmt.Printf("- Method: %s\n",r.RequestLine.HttpVersion)
	}
}
