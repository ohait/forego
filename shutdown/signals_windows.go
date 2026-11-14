package shutdown

import (
	"os"
	"os/signal"
)

func notifySignals(sigs chan<- os.Signal) <-chan os.Signal {
	signal.Notify(sigs, os.Interrupt)
	return nil
}
