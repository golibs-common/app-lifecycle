package app

import (
	"context"
	"os"
	"time"

	"github.com/golibs-common/app-lifecycle/clock"
	"github.com/golibs-common/app-lifecycle/event"
)

// defaultTimeout is the default timeout for starting or stopping an
// application. It can be configured with the [StartTimeout] and [StopTimeout]
// options.
const (
	defaultTimeout = 15 * time.Second
)

var (
	defaultLogger = event.DefaultLogger(os.Stderr)
	defaultClock  = clock.DefaultClock
)

type Option interface{}
type Options []Option

type App struct {
	clock        clock.Clock
	logger       event.Logger
	lifecycle    *Lifecycle
	startTimeout time.Duration
	stopTimeout  time.Duration

	receivers signalReceivers
	osExit    func(code int) // used for testing
}

func New(options Options) *App {
	app := &App{
		clock:        defaultClock,
		logger:       defaultLogger,
		startTimeout: defaultTimeout,
		stopTimeout:  defaultTimeout,
		receivers:    newSignalReceivers(),
	}
	app.lifecycle = NewLifecycle(app.logger, app.clock)
	app.AddOptions(options...)
	return app
}

func (app *App) SetLogger(logger event.Logger) *App {
	if logger == nil {
		logger = event.NopLogger()
	}
	app.logger = logger
	app.lifecycle.logger = logger
	return app
}

func (app *App) ResetDefaultLogger() *App {
	app.logger = defaultLogger
	app.lifecycle.logger = defaultLogger
	return app
}

func (app *App) SetClock(clock clock.Clock) *App {
	app.clock = clock
	app.lifecycle.clock = clock
	return app
}

func (app *App) SetStartTimeout(timeout time.Duration) *App {
	app.startTimeout = timeout
	return app
}

func (app *App) SetStopTimeout(timeout time.Duration) *App {
	app.stopTimeout = timeout
	return app
}

func (app *App) AddOptions(args ...Option) *App {
	var hooks []Hook
	for _, option := range args {
		switch opt := option.(type) {
		case Hook:
			hooks = append(hooks, opt)
		default:
			hook := ToStartHook(opt)
			hooks = append(hooks, hook)
		}
	}

	if len(hooks) > 0 {
		app.lifecycle.AddHooks(hooks...)
	}
	return app
}

func (app *App) Run() {
	if code := app.run(app.Wait); code != 0 {
		app.exit(code)
	}
}

func (app *App) Wait() <-chan ShutdownSignal {
	app.receivers.Start()
	return app.receivers.Wait()
}

func (app *App) Done() <-chan os.Signal {
	app.receivers.Start()
	return app.receivers.Done()
}

func (app *App) run(done func() <-chan ShutdownSignal) (exitCode int) {
	startCtx, cancel := app.clock.WithTimeout(context.Background(), app.startTimeout)
	defer cancel()

	if err := app.lifecycle.Start(startCtx); err != nil {
		return 1
	}

	sig := <-done()
	app.logger.LogEvent(&event.Stopping{Signal: sig.Signal})
	exitCode = sig.ExitCode

	stopCtx, cancel := app.clock.WithTimeout(context.Background(), app.stopTimeout)
	defer cancel()

	if err := app.lifecycle.Stop(stopCtx); err != nil {
		return 1
	}
	return
}

func (app *App) exit(code int) {
	osExit := os.Exit
	if app.osExit != nil {
		osExit = app.osExit
	}
	osExit(code)
}
