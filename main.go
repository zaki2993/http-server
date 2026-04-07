package main
import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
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
	file,err := os.Open("messages.txt")
	if err != nil{
		log.Fatal(err)
	}
	for line := range getLinesChannel(file){
	fmt.Printf("Read: %s\n",line)
	}
}
