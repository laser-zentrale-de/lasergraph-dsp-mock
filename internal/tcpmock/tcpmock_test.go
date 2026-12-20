package tcpmock

import (
	"bytes"
	"net"
	"strings"
	"testing"
	"time"

	"lasergraph-dsp-mock/internal/logger"
)

func TestHandleLogsLinesWithoutReply(t *testing.T) {
	var output bytes.Buffer
	server, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		handle(server, logger.NewWithWriter("tcp:8210", &output))
		close(done)
	}()
	if _, err := client.Write([]byte("hello\r\n\npartial")); err != nil {
		t.Fatal(err)
	}
	client.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
	if n, err := client.Read(make([]byte, 1)); n != 0 || err == nil {
		t.Fatalf("mock replied: n=%d err=%v", n, err)
	}
	client.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handler did not close")
	}
	for _, expected := range []string{"[tcp:8210] connected from", `line: "hello"`, `line: ""`, `line: "partial"`, "closed (3 lines)"} {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("missing %q in %s", expected, output.String())
		}
	}
}
