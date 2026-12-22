package main

// A runtime.Caller reached through an INTERFACE or FUNC-VALUE call, or through another package's
// skip-carrying Callers, must still see every Go frame on the path: the callee skips a fixed number of
// frames to name the line that called the library (logr's funcr, klog's sink path, zap's AddCaller). In
// the converted program a forwarder on the path must neither vanish (inlined once its caller is optimized)
// nor gain a frame (a generated value adapter). Each case runs many times, so that the calling function is
// recompiled optimized: the first answer and every later one must name the same line.

import (
	"fmt"
	"path/filepath"
	"runtime"
	"time"

	"CallerViaInterface/sinklib"
)

func where(skip int, msg string) string {
	_, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return msg + " ???"
	}
	return fmt.Sprintf("%s %s:%d", msg, filepath.Base(file), line)
}

// valueSink implements the interface with a VALUE receiver, ptrSink with a POINTER receiver.
type valueSink struct{ base int }

func (s valueSink) Info(depth int, msg string) string { return where(s.base+depth, msg) }

type ptrSink struct{ base int }

func (s *ptrSink) Info(depth int, msg string) string { return where(s.base+depth, msg) }

// localSink is a same-package interface: viaIface is the only frame between the call and the sink.
type localSink interface {
	Info(depth int, msg string) string
}

func viaIface(s localSink, msg string) string { return s.Info(0, msg) }

func helper(l sinklib.Logger, msg string) string { return l.WithCallDepth(1).Info(msg) }

// run answers the first call, then whether the answer still holds once the function has been called often
// enough, and long enough ago, to be recompiled optimized.
func run(f func() string) {
	first := f()
	for i := 0; i < 200; i++ {
		f()
	}
	time.Sleep(300 * time.Millisecond)
	fmt.Println(first, f() == first)
}

func main() {
	vl := sinklib.New(valueSink{base: 2})
	pl := sinklib.New(&ptrSink{base: 2})
	core := &sinklib.Core{}

	run(func() string { return where(0, "direct") })
	run(func() string { return vl.Info("value sink") })
	run(func() string { return pl.Info("pointer sink") })
	run(func() string { return helper(vl, "call depth") })
	run(func() string { return viaIface(valueSink{base: 2}, "local value") })
	run(func() string { return viaIface(&ptrSink{base: 2}, "local pointer") })
	run(func() string { return sinklib.Emit(func(msg string) string { return where(2, msg) }, "func value") })
	run(func() string { return core.Info("cross-package callers") })
	run(func() string { return sinklib.Stack("skip handed on") })
}
