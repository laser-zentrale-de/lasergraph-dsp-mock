// Command lasergraph-dsp-mock starts all mocks and logs their traffic to the console.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"lasergraph-dsp-mock/internal/tcpmock"
)

// mock is implemented by every mock subpackage.
type mock interface {
	Start() error
	Close()
}

func run() error {
	tcp, err := tcpmock.FromEnv()
	if err != nil {
		return err
	}
	mocks := []mock{tcp} // add further mocks here
	for _, m := range mocks {
		if err := m.Start(); err != nil {
			return err
		}
		defer m.Close()
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)
	<-stop
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
