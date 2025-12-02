package app

import (
	"fmt"
	"os"
	"sync"
)

type broadcast struct {
	m    sync.Mutex
	last *ShutdownSignal
	done []chan os.Signal
	wait []chan ShutdownSignal
}

func (b *broadcast) reset() {
	b.m.Lock()
	defer b.m.Unlock()
	b.last = nil
}

func (b *broadcast) Done() <-chan os.Signal {
	b.m.Lock()
	defer b.m.Unlock()

	ch := make(chan os.Signal, 1)
	if b.last != nil {
		ch <- b.last.Signal
	}
	b.done = append(b.done, ch)
	return ch
}

func (b *broadcast) Wait() <-chan ShutdownSignal {
	b.m.Lock()
	defer b.m.Unlock()

	ch := make(chan ShutdownSignal, 1)
	b.wait = append(b.wait, ch)
	return ch
}

func (b *broadcast) Broadcast(sig ShutdownSignal) error {
	b.m.Lock()
	defer b.m.Unlock()

	b.last = &sig
	channels, unsent := b.broadcast(sig, b.broadcastDone, b.broadcastWait)

	if unsent > 0 {
		return &unsentSignalError{Signal: sig, Unsent: unsent, Total: channels}
	}
	return nil
}

func (b *broadcast) broadcast(
	signal ShutdownSignal,
	anchors ...func(ShutdownSignal) (int, int),
) (int, int) {
	var channels, unsent int
	for _, anchor := range anchors {
		c, u := anchor(signal)
		channels += c
		unsent += u
	}
	return channels, unsent
}

func (b *broadcast) broadcastDone(signal ShutdownSignal) (int, int) {
	var unsent int
	for _, ch := range b.done {
		select {
		case ch <- signal.Signal:
		default:
			unsent++
		}
	}
	return len(b.done), unsent
}

func (b *broadcast) broadcastWait(signal ShutdownSignal) (int, int) {
	var unsent int
	for _, ch := range b.wait {
		select {
		case ch <- signal:
		default:
			unsent++
		}
	}
	return len(b.wait), unsent
}

type unsentSignalError struct {
	Signal ShutdownSignal
	Unsent int
	Total  int
}

func (err *unsentSignalError) Error() string {
	return fmt.Sprintf(
		"send %v signal: %v/%v channels are blocked",
		err.Signal,
		err.Unsent,
		err.Total,
	)
}
