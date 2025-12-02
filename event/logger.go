package event

type Logger interface {
	LogEvent(Event)
}

func NopLogger() Logger {
	return nopLogger{}
}

type nopLogger struct{}

func (nopLogger) LogEvent(Event) {}

func (nopLogger) String() string {
	return "NopLogger"
}
