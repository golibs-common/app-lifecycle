package app

import (
	"context"
	"reflect"
)

// Discrete function signatures that are allowed as part of a [Callable].
type (
	Func             = func()
	ErrorFunc        = func() error
	ContextFunc      = func(context.Context)
	ContextErrorFunc = func(context.Context) error
)

// Reflection types for each of the supported hook function signatures. These
// are used in cases in which the Callable constraint matches a user-defined
// function type that cannot be converted to an underlying function type with
// a conventional conversion or type switch.
var (
	_reflFunc             = reflect.TypeOf(Func(nil))
	_reflErrorFunc        = reflect.TypeOf(ErrorFunc(nil))
	_reflContextFunc      = reflect.TypeOf(ContextFunc(nil))
	_reflContextErrorFunc = reflect.TypeOf(ContextErrorFunc(nil))
)

// A Callable is a constraint that matches functions that are, or can be
// converted to, functions suitable for a Hook.
//
// Callable must be identical to [HookFunc].
type Callable interface{}

func Wrap[T Callable](x T) (ContextErrorFunc, string) {
	//if x == nil {
	//	return nil, ""
	//}

	switch fn := any(x).(type) {
	case ContextErrorFunc:
		return fn, funcName(fn)
	case Func:
		return func(ctx context.Context) error { fn(); return nil }, funcName(fn)
	case ContextFunc:
		return func(ctx context.Context) error { fn(ctx); return nil }, funcName(fn)
	case ErrorFunc:
		return func(ctx context.Context) error { return fn() }, funcName(fn)
	}

	reflVal := reflect.ValueOf(x)
	switch {
	case reflVal.CanConvert(_reflFunc):
		return Wrap(reflVal.Convert(_reflFunc).Interface().(Func))
	case reflVal.CanConvert(_reflErrorFunc):
		return Wrap(reflVal.Convert(_reflErrorFunc).Interface().(ErrorFunc))
	case reflVal.CanConvert(_reflContextFunc):
		return Wrap(reflVal.Convert(_reflContextFunc).Interface().(ContextFunc))
	default:
		// Is already convertible to ContextErrorFunc.
		return Wrap(reflVal.Convert(_reflContextErrorFunc).Interface().(ContextErrorFunc))
	}
}

// A Hook is a pair of start and stop callbacks, either of which can be nil,
// plus a string identifying the supplier of the hook.
type Hook struct {
	OnStart     ContextErrorFunc
	OnStop      ContextErrorFunc
	OnStartName string
	OnStopName  string
}

type HookFunc Callable

func NewHook[T HookFunc](start T, stop T) Hook {
	onStart, onStartName := Wrap(start)
	onStop, stopName := Wrap(stop)
	return Hook{onStart, onStop, onStartName, stopName}
}

func ToStartHook[T HookFunc](start T) Hook {
	onStart, onStartName := Wrap(start)
	return Hook{onStart, nil, onStartName, ""}
}

func ToStopHook[T HookFunc](stop T) Hook {
	onStop, stopName := Wrap(stop)
	return Hook{nil, onStop, "", stopName}
}
