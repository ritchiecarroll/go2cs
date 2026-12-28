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

// Each log* function is printWithKlog's shape: a loop body that makes one logging call, and is the frame the sink
// must name.
func logDirect(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		logger.Info("direct", "k", i)
	}
}

func logVerbose(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.V(logger).InfoS("verbose", "k", i)
	}
}

func logVerboseDepth(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.V(logger).InfoSDepth(0, "verbose depth", "k", i)
	}
}

func logBridge(logger logr.Logger, b infoer) {
	for i := 0; i < 1; i++ {
		b.Info(logger, "bridge", "k", i)
	}
}

func logHelper(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Helper(logger, "helper", "k", i)
	}
}

func logCycle(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Ping(logger, 0, 3, "cycle")
	}
}

// on is a branch condition the compiler cannot fold.
var on = true

// viaExpr calls InfoSDepth as a method expression, its receiver first, inside a branch: the depth of 1 skips
// viaExpr, so the sink names logExpr's line.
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

// logReport and logDispatch log through apimachinery's shape: a package function that hands the call to a list of
// handlers, and one that hands it to writers behind an interface. The depth of 3 skips the handler, the loop over the
// list and the package function.
func logReport(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Report(logger, "report", "k", i)
	}
}

func logDispatch(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.Dispatch(logger, "dispatch", "k", i)
	}
}

// logLiteral and logLocate do the same with a list of func literals, the second with a skip that is a variable.
func logLiteral(logger logr.Logger) {
	for i := 0; i < 1; i++ {
		kloglike.ReportLiteral(logger, "literal", i)
	}
}

func logLocate() {
	for i := 0; i < 1; i++ {
		last = kloglike.Locate("locate")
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
	b := &bridge{}

	run(func() { logDirect(logger) })
	run(func() { logVerbose(logger) })
	run(func() { logVerboseDepth(logger) })
	run(func() { logBridge(logger, b) })
	run(func() { logHelper(logger) })
	run(func() { logCycle(logger) })
	run(func() { logExpr(logger) })
	run(func() { logReport(logger) })
	run(func() { logDispatch(logger) })
	run(func() { logLiteral(logger) })
	run(func() { logLocate() })
}
