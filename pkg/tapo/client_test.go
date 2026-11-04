package tapo

import (
	"io"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

func serveResponse(t *testing.T, body string) net.Conn {
	client, server := net.Pipe()
	go func() {
		defer server.Close()
		buf := make([]byte, 1024)
		if _, err := server.Read(buf); err != nil {
			return
		}
		_, _ = io.WriteString(server, "----device-stream-boundary--\r\n"+
			"Content-Type: application/json\r\n\r\n"+body+"\r\n"+
			"----device-stream-boundary--\r\n")
	}()
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestRequest(t *testing.T) {
	c := &Client{}

	conn := serveResponse(t, `{"type":"response", "seq":3, "params":{"error_code":0, "session_id":"7"}}`)
	session, err := c.Request(conn, []byte(`{}`))
	require.NoError(t, err)
	require.Equal(t, "7", session)

	// talk channel already taken by another session
	conn = serveResponse(t, `{"type":"response", "seq":3, "params":{"error_code":-52411, "session_id":"202"}}`)
	_, err = c.Request(conn, []byte(`{}`))
	require.Error(t, err)

	conn = serveResponse(t, `{"type":"response", "seq":3, "params":{"error_code":0}}`)
	_, err = c.Request(conn, []byte(`{}`))
	require.Error(t, err)
}
