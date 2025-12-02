package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/golibs-common/app-lifecycle/clock"
	"github.com/golibs-common/app-lifecycle/event"
)

type appState int

const (
	stopped appState = iota
	starting
	started
	stopping
)

func (s appState) String() string {
	return [...]string{"stopped", "starting", "started", "stopping"}[s]
}

type Lifecycle struct {
	mu           sync.Mutex
	logger       event.Logger
	clock        clock.Clock
	state        appState
	hooks        []Hook
	numStarted   int
	runningHook  Hook
	startRecords HookRecords
	stopRecords  HookRecords
}

func NewLifecycle(logger event.Logger, clock clock.Clock) *Lifecycle {
	return &Lifecycle{logger: logger, clock: clock}
}

func (l *Lifecycle) AddHooks(args ...Hook) {
	l.hooks = append(l.hooks, args...)
}

func (l *Lifecycle) Start(ctx context.Context) error {
	if ctx == nil {
		return errors.New("called OnStart with nil context")
	}

	l.mu.Lock()
	if l.state != stopped {
		l.mu.Unlock()
		return errors.New("called OnStart when in state " + l.state.String())
	}

	l.numStarted = 0
	l.state = starting
	l.startRecords = make(HookRecords, 0, len(l.hooks))
	l.mu.Unlock()

	currState := starting
	defer func() {
		l.mu.Lock()
		l.state = currState
		l.mu.Unlock()
	}()

	for _, hook := range l.hooks {
		if err := ctx.Err(); err != nil {
			return err
		}

		if hook.OnStart != nil {
			l.mu.Lock()
			l.runningHook = hook
			l.mu.Unlock()

			// Run the start hook
			duration, err := l.runStartHook(ctx, hook)
			if err != nil {
				return err
			}

			l.mu.Lock()
			l.startRecords = append(l.startRecords, HookRecord{
				Func:     hook.OnStart,
				FuncName: hook.OnStartName,
				Duration: duration,
			})
			l.mu.Unlock()
		}
		l.numStarted++
	}

	currState = started
	return nil
}

func (l *Lifecycle) runStartHook(ctx context.Context, hook Hook) (duration time.Duration, err error) {
	funcName := hook.OnStartName
	l.logger.LogEvent(&event.OnStartExecuting{FuncName: funcName})
	defer func() {
		l.logger.LogEvent(&event.OnStartExecuted{
			FuncName: funcName,
			Duration: duration,
			Err:      err,
		})
	}()

	begin := l.clock.Now()
	err = hook.OnStart(ctx)
	duration = l.clock.Since(begin)
	return
}

func (l *Lifecycle) Stop(ctx context.Context) error {
	if ctx == nil {
		return errors.New("called OnStop with nil context")
	}

	l.mu.Lock()
	if l.state != started && l.state != starting {
		defer l.mu.Unlock()
		return nil
	}
	l.state = stopping
	l.mu.Unlock()

	defer func() {
		l.mu.Lock()
		l.state = stopped
		l.mu.Unlock()
	}()

	l.mu.Lock()
	l.stopRecords = make(HookRecords, 0, l.numStarted)
	allHooks := l.hooks
	numStarted := l.numStarted
	l.mu.Unlock()

	var errs []error
	for ; numStarted > 0; numStarted-- {
		if err := ctx.Err(); err != nil {
			return err
		}

		hook := allHooks[numStarted-1]
		if hook.OnStop == nil {
			continue
		}

		l.mu.Lock()
		l.runningHook = hook
		l.mu.Unlock()

		duration, err := l.runStopHook(ctx, hook)
		if err != nil {
			errs = append(errs, err)
		}

		l.mu.Lock()
		l.stopRecords = append(l.stopRecords, HookRecord{
			Func:     hook.OnStop,
			FuncName: hook.OnStopName,
			Duration: duration,
		})
		l.mu.Unlock()
	}

	return errors.Join(errs...)
}

func (l *Lifecycle) runStopHook(ctx context.Context, hook Hook) (duration time.Duration, err error) {
	funcName := hook.OnStopName
	l.logger.LogEvent(&event.OnStopExecuting{FuncName: funcName})
	defer func() {
		l.logger.LogEvent(&event.OnStopExecuted{
			FuncName: funcName,
			Duration: duration,
			Err:      err,
		})
	}()

	begin := l.clock.Now()
	err = hook.OnStop(ctx)
	duration = l.clock.Since(begin)
	return
}
