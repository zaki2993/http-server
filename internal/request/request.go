package request

import (
	"io"
	"strings"
	"fmt"
)

type RequestLine struct{
	Method string
	RequestTarget string
	HttpVersion string
}

type Request struct{
	RequestLine RequestLine
}

var BAD_REQUEST = fmt.Errorf("Bad request line")
var UNSUPPORTED_HTTP_VERSION = fmt.Errorf("unsupported http version")
var SEPERATOR = "\r\n"

func parseRequestLine(request string)(*RequestLine,string,error){
	indx := strings.Index(request,SEPERATOR)
	if indx == -1{
		return nil,request,BAD_REQUEST
	}
	requestLine := request[:indx]
	restLine := request[indx+len(SEPERATOR):]
	fields := strings.Split(requestLine," ")
	if len(fields) != 3{
		return nil,restLine,BAD_REQUEST		
	}
	if fields[0] != strings.ToUpper(fields[0]){
		return nil,request,BAD_REQUEST
	}
  httpVersion := fields[2]
	i := strings.Index(httpVersion,"/")
	if i >= len(httpVersion) - 1 || i == -1{
		return nil,request,BAD_REQUEST
	}
	protocol := httpVersion[:i]
	vs := httpVersion[i+1:]
	if vs != "1.1" || protocol != "HTTP"{
		return nil,request,UNSUPPORTED_HTTP_VERSION
	}
	fields[2] = vs
	return &RequestLine{Method: fields[0],RequestTarget: fields[1],HttpVersion: fields[2]},restLine,nil
}

	func RequestFromReader(reader io.Reader) (*Request, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	rl,_,err := parseRequestLine(string(data))
	if err != nil {
		return nil, err
	}
	return &Request{RequestLine: *rl},nil
}
