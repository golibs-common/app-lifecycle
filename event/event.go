package event

import (
	"os"
	"time"
)

type Event interface {
	event()
}

type OnStartExecuting struct {
	Caller   string
	FuncName string
}

func (*OnStartExecuting) event() {}

type OnStartExecuted struct {
	Caller   string
	FuncName string
	Duration time.Duration
	Err      error
}

func (*OnStartExecuted) event() {}

type OnStopExecuting struct {
	Caller   string
	FuncName string
}

func (*OnStopExecuting) event() {}

type OnStopExecuted struct {
	Caller   string
	FuncName string
	Duration time.Duration
	Err      error
}

func (*OnStopExecuted) event() {}

type Started struct {
	Err error
}

func (*Started) event() {}

type Stopping struct {
	Signal os.Signal
}

func (*Stopping) event() {}

type Stopped struct {
	Err error
}

func (*Stopped) event() {}
