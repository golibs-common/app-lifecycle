package app

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

var (
	_sigINT  = syscall.SIGINT
	_sigTERM = syscall.SIGTERM
)

type ShutdownSignal struct {
	Signal   os.Signal
	ExitCode int
}

func (sig ShutdownSignal) String() string {
	return sig.Signal.String()
}

type signalReceivers struct {
	m        sync.Mutex
	signals  chan os.Signal
	shutdown chan struct{}
	finished chan struct{}

	notify     func(c chan<- os.Signal, sig ...os.Signal)
	stopNotify func(c chan<- os.Signal)

	b *broadcast
}

func newSignalReceivers() signalReceivers {
	return signalReceivers{
		signals:    make(chan os.Signal, 1),
		notify:     signal.Notify,
		stopNotify: signal.Stop,
		b:          &broadcast{},
	}
}

func (recv *signalReceivers) relayer() {
	defer func() { recv.finished <- struct{}{} }()

	select {
	case <-recv.shutdown:
		return
	case signal := <-recv.signals:
		recv.b.Broadcast(ShutdownSignal{Signal: signal})
	}
}

func (recv *signalReceivers) running() bool {
	return recv.shutdown != nil && recv.finished != nil
}

func (recv *signalReceivers) Wait() <-chan ShutdownSignal {
	return recv.b.Wait()
}

func (recv *signalReceivers) Done() <-chan os.Signal {
	return recv.b.Done()
}

func (recv *signalReceivers) Start() {
	recv.m.Lock()
	defer recv.m.Unlock()

	if recv.running() {
		return
	}

	recv.finished = make(chan struct{}, 1)
	recv.shutdown = make(chan struct{}, 1)
	recv.notify(recv.signals, os.Interrupt, _sigINT, _sigTERM)
	go recv.relayer()
}

func (recv *signalReceivers) Stop(ctx context.Context) error {
	recv.m.Lock()
	defer recv.m.Unlock()
	recv.stopNotify(recv.signals)

	if !recv.running() {
		return nil
	}

	recv.shutdown <- struct{}{}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-recv.finished:
		close(recv.shutdown)
		close(recv.finished)
		recv.shutdown = nil
		recv.finished = nil
		recv.b.reset()
		return nil
	}
}
