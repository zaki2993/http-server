package main

import (
	"fmt"
	"log"
	"os"
)
func main(){
	file,err := os.Open("messages.txt")
	if err != nil{
		log.Fatal(err)
	}
	for {
	slice := make([]byte,8)
		n,err := file.Read(slice)
		if err != nil{
			log.Fatal(err)
		}
		fmt.Printf("%s\n",string(slice[:n]))
	}

}
