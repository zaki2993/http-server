package request

import (
	"strings"
	"testing"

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
