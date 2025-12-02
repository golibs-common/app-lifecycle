package app

import (
	"fmt"
	"reflect"
	"runtime"
)

func funcName(fn interface{}) string {
	fnValue := reflect.ValueOf(fn)
	if fnValue.Kind() != reflect.Func {
		return fmt.Sprint(fn)
	}
	return runtime.FuncForPC(fnValue.Pointer()).Name()
}
