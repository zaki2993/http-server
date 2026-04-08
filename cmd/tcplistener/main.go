package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)
func getLinesChannel(f io.ReadCloser) <-chan string{
	out := make(chan string,1)
	go func(){
		defer close(out)
		defer f.Close()
		var str string
		for{
			buffer := make([]byte,8)
			n,err := f.Read(buffer)
			if err != nil{
				log.Fatal(err)
			}
			buffer = buffer[:n]
			i := bytes.IndexByte(buffer,'\n')
			if i != -1 {
				str += string(buffer[:i])
				buffer = buffer[i+1:]
				out <- str
				str = ""
			}
			str += string(buffer)
		}
	}()
	return out
}
func main(){
	ln,err := net.Listen("tcp",":8080")
	if err != nil{
		log.Fatal(err)
	}
	for{
		conn,err := ln.Accept()
		if err != nil{
			log.Print(err)
			continue
		}
		lines := getLinesChannel(conn)
		for line := range lines{
			fmt.Printf("Read: %s\n",line)
		}

		

	}
}
