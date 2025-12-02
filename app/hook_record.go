package app

import (
	"fmt"
	"io"
	"strings"
	"time"
)

type Frame struct {
	Function string
	File     string
	Line     int
}

type HookRecord struct {
	CallerFrame Frame
	Func        ContextErrorFunc
	FuncName    string
	Duration    time.Duration
}

func (r HookRecord) String() string {
	return fmt.Sprintf("%s took %v from %s", r.FuncName, r.Duration, r.CallerFrame)
}

type HookRecords []HookRecord

func (rs HookRecords) String() string {
	var builder strings.Builder
	for _, r := range rs {
		_, _ = fmt.Fprintf(&builder, "%s", r)
	}
	return builder.String()
}

func (rs HookRecords) Len() int           { return len(rs) }
func (rs HookRecords) Swap(i, j int)      { rs[i], rs[j] = rs[j], rs[i] }
func (rs HookRecords) Less(i, j int) bool { return rs[i].Duration > rs[j].Duration }

func (rs HookRecords) Format(s fmt.State, verb rune) {
	if !s.Flag('+') {
		_, _ = io.WriteString(s, rs.String())
		return
	}

	for _, r := range rs {
		_, _ = fmt.Fprintf(s, "\n%s took %v from:\n\t%+v", r.FuncName, r.Duration, r.CallerFrame)
	}
	_, _ = fmt.Fprintln(s)
}
