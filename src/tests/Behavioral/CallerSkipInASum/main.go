// CallerSkipInASum has log helpers that count their own frame with a sum, runtime.Caller(skip + 1), take the count from a field, a
// local variable, a literal's surroundings or an option, or walk up the stack for a name. Small functions, loops and literals stand
// between the helper and the line it names, and the calls are made 30,000 times, as .NET optimizes the program meanwhile. Go names one
// line for each.
package main

import (
	"fmt"
	"path"
	"runtime"
	"strings"

	"go2cs/CallerSkipInASum/lib"
)

func name(pc uintptr, file string, line int) string {
	return fmt.Sprintf("%s %s:%d", runtime.FuncForPC(pc).Name(), path.Base(file), line)
}

// The sums.

func where(skip int) string {
	pc, file, line, _ := runtime.Caller(skip + 1)
	return name(pc, file, line)
}

func first(skip int) string {
	pc, file, line, _ := runtime.Caller(1 + skip)
	return name(pc, file, line)
}

func less(skip int) string {
	pc, file, line, _ := runtime.Caller(skip - 1)
	return name(pc, file, line)
}

var base = 1

const own = 1

func both(skip int) string {
	pc, file, line, _ := runtime.Caller((skip + base - 1) + own)
	return name(pc, file, line)
}

func callers(skip int) string {
	pcs := make([]uintptr, 1)
	n := runtime.Callers(skip+2, pcs)
	frame, _ := runtime.CallersFrames(pcs[:n]).Next()
	return name(frame.PC, frame.File, frame.Line)
}

func handed(skip int) string { s := where(skip + 1); return s }
func twice(skip int) string  { s := handed(skip + 1); return s }

// The count in a variable.

func local(skip int) string {
	depth := skip + 1
	pc, file, line, _ := runtime.Caller(depth)
	return name(pc, file, line)
}

func raised(skip int) string {
	skip++
	pc, file, line, _ := runtime.Caller(skip)
	return name(pc, file, line)
}

func chosen(deep bool) string {
	skip := 1
	if deep {
		skip += 1
	}
	pc, file, line, _ := runtime.Caller(skip)
	return name(pc, file, line)
}

func asked() int { return 1 }

func called() string {
	pc, file, line, _ := runtime.Caller(asked() + 1)
	return name(pc, file, line)
}

type options struct{ skip int }
type entry struct{ opts *options }

func (e entry) write() string {
	pc, file, line, _ := runtime.Caller(e.opts.skip + 2)
	return name(pc, file, line)
}

func (e entry) Info() string { s := e.write(); return s }

// Each of several given counts is a count, and not a walk.
func given(skips ...int) string {
	s := ""
	for _, skip := range skips {
		pc, file, line, _ := runtime.Caller(skip + 1)
		s += name(pc, file, line) + ";"
	}
	return s
}

// A walk looks for a name, so it counts nothing.
func walk() string {
	for i := 1; ; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			return "none"
		}
		if n := name(pc, file, line); strings.Contains(n, "main.use") {
			return n[:strings.Index(n, " ")]
		}
	}
}

// trace lists the functions above it, up to main.main.
func trace() string {
	s := ""
	for i := 1; ; i++ {
		pc, _, _, ok := runtime.Caller(i)
		n := runtime.FuncForPC(pc).Name()
		if !ok || n == "main.main" {
			return s
		}
		s += strings.TrimPrefix(n, "main.") + " "
	}
}

func looping() string {
	s := ""
	for i := 0; i < 1; i++ {
		s += trace()
	}
	return s
}

func loopingAgain() string {
	s := ""
	for i := 0; i < 1; i++ {
		s += looping()
	}
	return s
}

func switching(n int) string {
	switch n {
	case 0:
		return trace() + "0"
	}
	return ""
}

func switchingAgain(n int) string {
	switch n {
	case 0:
		return switching(n) + "0"
	}
	return ""
}

func nesting() string {
	inner := func() string { s := trace(); return s }
	middle := func() string { s := inner(); return s }
	outer := func() string { s := middle(); return s }
	s := outer()
	return s
}

func generic[T any](v T, skip int) string {
	pc, file, line, _ := runtime.Caller(skip + 1)
	return name(pc, file, line)
}

// The log functions: small, and each goes on after the call.

func logWhere() string   { s := where(1); return s }
func logFirst() string   { s := first(1); return s }
func logLess() string    { s := less(3); return s }
func logBoth() string    { s := both(1); return s }
func logCallers() string { s := callers(1); return s }
func logHanded() string  { s := handed(1); return s }
func logTwice() string   { s := twice(1); return s }
func logLocal() string   { s := local(1); return s }
func logRaised() string  { s := raised(1); return s }
func logChosen() string  { s := chosen(true); return s }
func logCalled() string  { s := called(); return s }
func logGiven() string   { s := given(1, 0); return s }
func logWalk() string    { s := walk(); return s }
func logGeneric() string { s := generic("x", 1); return s }
func logDeeper() string  { s := logDeep(); return s }
func logDeep() string    { s := where(2); return s }
func logLib() string     { s := lib.Where(1); return s }
func logAbove() string   { s := lib.Above(1); return s }
func logTrace() string   { s := lib.Trace(1); return s }

var valuer = lib.Valuer(2)

func logValuer() string { s := valuer(); return s }

// The lines Go names.

func useWhere() string   { s := logWhere(); return s }
func useFirst() string   { s := logFirst(); return s }
func useLess() string    { s := logLess(); return s }
func useBoth() string    { s := logBoth(); return s }
func useCallers() string { s := logCallers(); return s }
func useHanded() string  { s := logHanded(); return s }
func useTwice() string   { s := logTwice(); return s }
func useLocal() string   { s := logLocal(); return s }
func useRaised() string  { s := logRaised(); return s }
func useChosen() string  { s := logChosen(); return s }
func useCalled() string  { s := logCalled(); return s }
func useGiven() string   { s := logGiven(); return s }
func useWalk() string    { s := logWalk(); return s }
func useGeneric() string { s := logGeneric(); return s }
func useDeeper() string  { s := logDeeper(); return s }
func useLib() string     { s := logLib(); return s }
func useAbove() string   { s := logAbove(); return s }
func useTrace() string   { s := logTrace(); return s }
func useValuer() string  { s := logValuer(); return s }
func useEntry() string   { s := entry{&options{0}}.Info(); return s }
func useOwn() string     { s := lib.Own(); return s }
func useOwn2() string    { s := lib.Own2(); return s }
func useOwnUp() string   { s := lib.OwnUp(); return s }
func useInfo() string    { s := (&lib.Logger{}).Info(); return s }
func usePrint() string   { s := (&lib.Logger{Depth: 1}).Print(); return s }

func useLooping() string   { s := loopingAgain(); return s }
func useSwitching() string { s := switchingAgain(0); return s }
func useNesting() string   { s := nesting(); return s }

func main() {
	uses := []struct {
		name string
		use  func() string
	}{
		{"skip + 1", useWhere}, {"1 + skip", useFirst}, {"skip - 1", useLess}, {"a variable and a constant", useBoth},
		{"runtime.Callers", useCallers}, {"handed on", useHanded}, {"handed on twice", useTwice}, {"a local", useLocal},
		{"skip++", useRaised}, {"one of two", useChosen}, {"a call", useCalled}, {"given", useGiven}, {"a walk", useWalk},
		{"generic", useGeneric}, {"two frames", useDeeper}, {"another package", useLib}, {"another package, handed on", useAbove},
		{"another package, runtime.Callers", useTrace}, {"a literal's surroundings", useValuer}, {"an option", useEntry},
		{"within the package", useOwn}, {"within the package, two frames", useOwn2}, {"within the package, handed on", useOwnUp},
		{"a field", useInfo}, {"a field, two frames", usePrint},
		{"loops on the way", useLooping}, {"switches on the way", useSwitching}, {"literals on the way", useNesting},
	}
	for _, u := range uses {
		seen := map[string]int{}
		for range 30000 {
			seen[u.use()]++
		}
		fmt.Println(u.name, seen)
	}
}
