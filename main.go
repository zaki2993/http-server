package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)
func main(){
	file,err := os.Open("messages.txt")
	if err != nil{
		log.Fatal(err)
	}
	var str string
	for {
	buffer := make([]byte,8)
		n,err := file.Read(buffer)
		if err != nil{
			log.Fatal(err)
		}
		buffer = buffer[:n]
		i := bytes.IndexByte(buffer,'\n')
		if i != -1 {
			str += string(buffer[:i])
			buffer = buffer[i+1:]
			fmt.Printf("Read: %s\n",str)
			str = ""
		}
		str += string(buffer)
	}

}
