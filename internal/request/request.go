package request

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

type RequestLine struct{
	Method string
	RequestTarget string
	HttpVersion string
}

type parserState string
const(
	stateInit parserState = "init"
	stateDone parserState = "done"
)

type Request struct{
	RequestLine RequestLine
	state parserState
}

func NewRequest() *Request{
	return &Request{state: stateInit,}
}

func (r *Request) parse(data []byte)(int,error){
	if r.state == stateDone{
		return 0,fmt.Errorf("state is already done")
	}
	rl,readN,err := parseRequestLine(data)
	if err != nil{
		return 0,err
	}
	if readN == 0{
		return 0,nil
	}
	r.RequestLine = *rl
	r.state = stateDone
	return readN,nil
}

var BAD_REQUEST = fmt.Errorf("Bad request line")
var UNSUPPORTED_HTTP_VERSION = fmt.Errorf("unsupported http version")
var SEPARATOR = []byte("\r\n")

func parseRequestLine(b []byte) (*RequestLine, int, error) {
    idx := bytes.Index(b, SEPARATOR)
    if idx == -1 {
        return nil, 0, nil 
    }

    requestLine := b[:idx]
    fields := bytes.Split(requestLine, []byte(" "))
    if len(fields) != 3 {
        return nil, 0, BAD_REQUEST
    }

    method := string(fields[0])
    if method != strings.ToUpper(method) {
        return nil, 0, BAD_REQUEST
    }

    httpVersion := string(fields[2])
    i := strings.Index(httpVersion, "/")
    if i == -1 || i >= len(httpVersion)-1 {
        return nil, 0, BAD_REQUEST
    }

    protocol := httpVersion[:i]
    version := httpVersion[i+1:]
    if protocol != "HTTP" || version != "1.1" {
        return nil, 0, UNSUPPORTED_HTTP_VERSION
    }

    consumed := idx + len(SEPARATOR) // request line + \r\n
    return &RequestLine{
        Method:        method,
        RequestTarget: string(fields[1]),
        HttpVersion:   version,
    }, consumed, nil
}

func (r *Request) done() bool{
	return r.state == stateDone
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := NewRequest()
	buffer := make([]byte,1024)
	bufferLen := 0
	for !request.done(){
		n,err := reader.Read(buffer[bufferLen:])
		bufferLen += n
		if err == io.EOF {
    	break
		}
		if err != nil{
			return nil,err
		}
		readN,err := request.parse(buffer[:bufferLen])
		if err != nil{
			return nil,err
		}
		copy(buffer,buffer[readN:bufferLen])
		bufferLen -= readN
	}
	if request.state != stateDone{
		return nil,fmt.Errorf("incomplete request")
	}
	return request,nil
}
