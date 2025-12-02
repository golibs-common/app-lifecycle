package clock

import (
	"context"
	"time"
)

type Clock interface {
	Now() time.Time
	Since(time.Time) time.Duration
	Sleep(time.Duration)
	WithTimeout(context.Context, time.Duration) (context.Context, context.CancelFunc)
}

var DefaultClock Clock = systemClock{}

type systemClock struct{}

func (c systemClock) Now() time.Time {
	return time.Now()
}

func (c systemClock) Since(t time.Time) time.Duration {
	return time.Since(t)
}

func (c systemClock) Sleep(d time.Duration) {
	time.Sleep(d)
}

func (c systemClock) WithTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, d)
}
