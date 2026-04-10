package request

import (
	"strings"
	"testing"
	"io"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetRoot(t *testing.T) {
	r, err := RequestFromReader(strings.NewReader("GET / HTTP/1.1\r\nHost: localhost:42069\r\n\r\n"))
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
}

func TestGetWithPath(t *testing.T) {
	r, err := RequestFromReader(strings.NewReader("GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\n\r\n"))
	require.NoError(t, err)
	assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
}

func TestPostMethod(t *testing.T) {
	r, err := RequestFromReader(strings.NewReader("POST /submit HTTP/1.1\r\nHost: localhost\r\n\r\n"))
	require.NoError(t, err)
	assert.Equal(t, "POST", r.RequestLine.Method)
	assert.Equal(t, "/submit", r.RequestLine.RequestTarget)
}

func TestDeepPath(t *testing.T) {
	r, err := RequestFromReader(strings.NewReader("GET /a/b/c/d HTTP/1.1\r\nHost: localhost\r\n\r\n"))
	require.NoError(t, err)
	assert.Equal(t, "/a/b/c/d", r.RequestLine.RequestTarget)
}

// --- Bad request line structure ---

func TestMissingMethod(t *testing.T) {
	// only 2 fields — no method
	_, err := RequestFromReader(strings.NewReader("/coffee HTTP/1.1\r\nHost: localhost\r\n\r\n"))
	require.Error(t, err)
}

func TestMissingTarget(t *testing.T) {
	// only 2 fields — no target
	_, err := RequestFromReader(strings.NewReader("GET HTTP/1.1\r\nHost: localhost\r\n\r\n"))
	require.Error(t, err)
}

func TestTooManyFields(t *testing.T) {
	_, err := RequestFromReader(strings.NewReader("GET / extra HTTP/1.1\r\nHost: localhost\r\n\r\n"))
	require.Error(t, err)
}

func TestNoSeparator(t *testing.T) {
	// no \r\n at all
	_, err := RequestFromReader(strings.NewReader("GET / HTTP/1.1"))
	require.Error(t, err)
}

// --- Method casing ---

func TestLowercaseMethod(t *testing.T) {
	_, err := RequestFromReader(strings.NewReader("get / HTTP/1.1\r\nHost: localhost\r\n\r\n"))
	require.Error(t, err)
}

func TestMixedCaseMethod(t *testing.T) {
	_, err := RequestFromReader(strings.NewReader("Get / HTTP/1.1\r\nHost: localhost\r\n\r\n"))
	require.Error(t, err)
}

// --- HTTP version ---

func TestWrongVersion(t *testing.T) {
	_, err := RequestFromReader(strings.NewReader("GET / HTTP/2.0\r\nHost: localhost\r\n\r\n"))
	require.Error(t, err)
}

func TestMissingVersionSlash(t *testing.T) {
	_, err := RequestFromReader(strings.NewReader("GET / HTTP1.1\r\nHost: localhost\r\n\r\n"))
	require.Error(t, err)
}

func TestEmptyVersionAfterSlash(t *testing.T) {
	_, err := RequestFromReader(strings.NewReader("GET / HTTP/\r\nHost: localhost\r\n\r\n"))
	require.Error(t, err)
}

// --- Edge cases ---

func TestEmptyInput(t *testing.T) {
	_, err := RequestFromReader(strings.NewReader(""))
	require.Error(t, err)
}

func TestOnlyCRLF(t *testing.T) {
	_, err := RequestFromReader(strings.NewReader("\r\n"))
	require.Error(t, err)
}
type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

// Read reads up to len(p) or numBytesPerRead bytes from the string per call
// its useful for simulating reading a variable number of bytes per chunk from a network connection
func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	endIndex := cr.pos + cr.numBytesPerRead
	if endIndex > len(cr.data) {
		endIndex = len(cr.data)
	}
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n

	return n, nil
}
func TestChunkReader3Bytes(t *testing.T) {
	reader := &chunkReader{
		data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 3,
	}
	r, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
}

func TestChunkReader1Byte(t *testing.T) {
	reader := &chunkReader{
		data:            "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 1,
	}
	r, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
}
