package event

import "io"

func DefaultLogger(w io.Writer) Logger {
	return &ConsoleLogger{W: w}
}
