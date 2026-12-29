package cmux

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestMatchTimeout(t *testing.T) {
	for _, sent := range []string{"", "GE"} {
		mux := NewCMux()
		mux.MatchTimeout = 50 * time.Millisecond
		mux.HandlePrefix(HandlerFunc(func(conn net.Conn) {
			t.Errorf("%q is handled", sent)
			conn.Close()
		}), "GET ")
		client, server := net.Pipe()
		go mux.ServeConn(server)
		client.SetDeadline(time.Now().Add(5 * time.Second))
		if sent != "" {
			io.WriteString(client, sent)
		}
		if _, err := client.Read(make([]byte, 1)); err != io.EOF {
			t.Errorf("after %q: got %v, want the connection to be closed", sent, err)
		}
		client.Close()
	}
}

func TestMatchTimeoutEndsWithMatch(t *testing.T) {
	mux := NewCMux()
	mux.MatchTimeout = 100 * time.Millisecond
	got := make(chan error, 1)
	mux.HandlePrefix(HandlerFunc(func(conn net.Conn) {
		defer conn.Close()
		_, err := io.ReadFull(conn, make([]byte, len("GET /")))
		got <- err
	}), "GET ")
	client, server := net.Pipe()
	defer client.Close()
	go mux.ServeConn(server)
	client.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(client, "GET ")
	time.Sleep(200 * time.Millisecond)
	io.WriteString(client, "/")
	if err := <-got; err != nil {
		t.Fatalf("the handler is cut off: %v", err)
	}
}
