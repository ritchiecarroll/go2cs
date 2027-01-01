package sink

import "runtime"

type Text struct{ N int }

func (t *Text) Info(msg string) string {
	pc, _, _, _ := runtime.Caller(2)
	return runtime.FuncForPC(pc).Name()
}
