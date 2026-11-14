//go:build !windows

package shutdown

import (
	"os"
	"os/signal"
	"syscall"
)

func notifySignals(sigs chan<- os.Signal) <-chan os.Signal {
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	sigusr := make(chan os.Signal, 1)
	signal.Notify(sigusr, syscall.SIGUSR1)
	return sigusr
}
