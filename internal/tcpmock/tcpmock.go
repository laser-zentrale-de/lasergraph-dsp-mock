// Package tcpmock simulates Lasergraph DSPs over TCP. It logs received
// command lines but never replies, like a real DSP.
package tcpmock

import (
	"bufio"
	"io"
	"net"
	"strconv"
	"strings"

	"lasergraph-dsp-mock/internal/config"
	"lasergraph-dsp-mock/internal/logger"
)

// Mock listens on Count consecutive ports starting at Port.
type Mock struct {
	Host      string
	Port      int
	Count     int
	listeners []net.Listener
}

// FromEnv builds a Mock from TCP_HOST, TCP_PORT and TCP_COUNT.
func FromEnv() (*Mock, error) {
	port, err := config.Int("TCP_PORT", 8210)
	if err != nil {
		return nil, err
	}
	count, err := config.Int("TCP_COUNT", 3)
	if err != nil {
		return nil, err
	}
	return &Mock{Host: config.String("TCP_HOST", "0.0.0.0"), Port: port, Count: count}, nil
}

// Start opens all listeners and serves them in the background.
func (m *Mock) Start() error {
	for i := 0; i < m.Count; i++ {
		port := m.Port + i
		address := net.JoinHostPort(m.Host, strconv.Itoa(port))
		listener, err := net.Listen("tcp", address)
		if err != nil {
			m.Close()
			return err
		}
		m.listeners = append(m.listeners, listener)
		log := logger.New("tcp:" + strconv.Itoa(port))
		log.Printf("listening on %s", address)
		go serve(listener, log)
	}
	return nil
}

// Close stops all listeners.
func (m *Mock) Close() {
	for _, listener := range m.listeners {
		listener.Close()
	}
	m.listeners = nil
}

func serve(listener net.Listener, log *logger.Logger) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go handle(conn, log)
	}
}

func handle(conn net.Conn, log *logger.Logger) {
	defer conn.Close()
	log.Printf("connected from %s", conn.RemoteAddr())
	reader := bufio.NewReader(conn)
	lines := 0
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			lines++
			text := strings.ToValidUTF8(strings.TrimRight(line, "\r\n"), "\uFFFD")
			log.Printf("line: %q", text)
		}
		if err != nil {
			if err != io.EOF {
				log.Printf("connection error: %s", err)
			}
			break
		}
	}
	log.Printf("closed (%d lines)", lines)
}
