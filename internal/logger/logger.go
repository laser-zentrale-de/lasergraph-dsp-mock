// Package logger writes timestamped, tagged console lines shared by all mocks.
package logger

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

var mu sync.Mutex

// Logger prefixes every line with a timestamp and a tag such as "tcp:8210".
type Logger struct {
	tag string
	out io.Writer
}

// New returns a Logger writing to stdout.
func New(tag string) *Logger {
	return &Logger{tag: tag, out: os.Stdout}
}

// NewWithWriter returns a Logger writing to out.
func NewWithWriter(tag string, out io.Writer) *Logger {
	return &Logger{tag: tag, out: out}
}

// Printf logs one formatted line.
func (l *Logger) Printf(format string, args ...any) {
	mu.Lock()
	defer mu.Unlock()
	fmt.Fprintf(l.out, "%s [%s] %s\n", time.Now().Format("15:04:05.000"), l.tag, fmt.Sprintf(format, args...))
}
