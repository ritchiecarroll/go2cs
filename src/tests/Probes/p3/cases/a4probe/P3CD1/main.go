package main

// Runs with TieredCompilation off (runtimeconfig.template.json), as the converted -tests host does.
//
// A frame count that reaches the sink through logr's WithCallDepth must see every Go frame it counts. klog's
// Verbose.InfoS hands infoS a depth and infoS adds two before calling WithCallDepth, so InfoS's frame is counted
// although no function on the path calls runtime.Caller; klogr's sink adds its own depth the same way through
// InfoSDepth. In the converted program such a small method must not vanish into its caller (the optimizing JIT
// inlines it), or the reported line moves one frame out. Each case runs many times, so that the calling
// function is recompiled optimized: the first answer and every later one must name the same line.

import (
	"fmt"
	"path/filepath"
	"runtime"
	"time"

	"github.com/go-logr/logr"

	"CallerViaCallDepth/kloglike"
	"CallerViaCallDepth/mid"
)

// last is what the sink recorded: the message and the line it was logged from.
var last string

// sink records the frame depth+2 above its own Info: Info itself, then Logger.Info, then Logger.Info's caller.
type sink struct{}

func (sink) Info(depth int, msg string, keysAndValues ...any) {
	_, file, line, ok := runtime.Caller(depth + 2)
	if !ok {
		last = msg + " ???"
		return
	}
	last = fmt.Sprintf("%s %s:%d %d", msg, filepath.Base(file), line, len(keysAndValues))
}

// bridge is klogr's shape: a sink-side wrapper, reached through an interface, that adds one for its own frame and
// calls InfoSDepth.
type bridge struct{ depth int }

type infoer interface {
	Info(logger logr.Logger, msg string, keysAndValues ...any)
}

func (b *bridge) Info(logger logr.Logger, msg string, keysAndValues ...any) {
	kloglike.V(logger).InfoSDepth(b.depth+1, msg, keysAndValues...)
}

var on = true

// own sets the depth and logs in one statement, in this package.
func own(logger logr.Logger, depth int, msg string) {
	if on {
		logger.WithCallDepth(depth+1).Info(msg)
	}
}

func logStored(st *kloglike.Stored) {
	for i := 0; i < 1; i++ {
		st.Log("stored", "k", i)
	}
}

func logPassed(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Passed(logger, "passed")
	}
}

func logSub(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Sub(logger, 1, "sub")
	}
}

func logOuter(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Outer(logger, "outer")
	}
}

func viaKPlus(logger logr.Logger) {
	if on {
		kloglike.KPlus(logger, 0, "kplus")
	}
}

func logKPlus(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		viaKPlus(logger)
	}
}

func logLocal(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Local(logger, "local")
	}
}

func logConst(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Const(logger, "const")
	}
}

func logGen(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Gen(logger, 0, i)
	}
}

func viaViaGen(logger logr.Logger) {
	if on {
		kloglike.Gen(logger, 1, "s")
	}
}

func logViaGen(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		viaViaGen(logger)
	}
}

func logEmb(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Emb{Logger: logger}.Say("emb")
	}
}

func viaTwo(logger logr.Logger) {
	if on {
		kloglike.Two(logger, 0, 1, "two")
	}
}

func logTwo(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		viaTwo(logger)
	}
}

func logMid(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		mid.Wrap(logger, 0, "mid")
	}
}

func viaViaMid(logger logr.Logger) {
	if on {
		mid.Wrap(logger, 1, "via mid")
	}
}

func logViaMid(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		viaViaMid(logger)
	}
}

func viaExpr(logger logr.Logger) {
	if on {
		kloglike.Verbose.InfoSDepth(kloglike.V(logger), 1, "expr")
	}
}

func logExpr(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		viaExpr(logger)
	}
}

func viaOwn(logger logr.Logger) {
	if on {
		own(logger, 1, "own")
	}
}

func logOwn(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		viaOwn(logger)
	}
}

// run answers the first call, then whether the answer still holds once the function has been called often
// enough, and long enough ago, to be recompiled optimized.
func run(f func()) {
	f()
	first := last
	for i := 0; i < 200; i++ {
		f()
	}
	time.Sleep(300 * time.Millisecond)
	f()
	fmt.Println(first, last == first)
}

func main() {
	logger := logr.New(sink{})
	st := kloglike.NewStored(logger)

	run(func() { logStored(st) })
	run(func() { logPassed(logger) })
	run(func() { logSub(logger) })
	run(func() { logOuter(logger) })
	run(func() { logKPlus(logger) })
	run(func() { logLocal(logger) })
	run(func() { logConst(logger) })
	run(func() { logGen(logger) })
	run(func() { logViaGen(logger) })
	run(func() { logEmb(logger) })
	run(func() { logTwo(logger) })
	run(func() { logMid(logger) })
	run(func() { logViaMid(logger) })
	run(func() { logExpr(logger) })
	run(func() { logOwn(logger) })
}
