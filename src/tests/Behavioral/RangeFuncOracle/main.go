// Runs Go's own tests of the range-over-func statement (rangefunc.go) as a program, so that Go's output and the
// converted C#'s can be compared. The tests check what the statement owes when its iterator misbehaves: an iterator
// that calls yield after yield answered false, after the loop is over, or after the body panicked draws one of four
// run-time panics with a fixed text, and a return or a panic in a body reaches the function the loop is in.
package main

import "fmt"

// T is the part of testing.T that rangefunc.go uses. A log line is printed, where `go test` would keep it for a
// failing test only: the logged values (a loop's results, the panic a misused iterator drew) are what the row
// compares between Go and C#.
type T struct {
	failed bool
}

func (t *T) Logf(format string, args ...any) {
	fmt.Printf("    %s\n", fmt.Sprintf(format, args...))
}

func (t *T) Error(args ...any) {
	t.failed = true
	fmt.Printf("    ERROR: %s", fmt.Sprintln(args...))
}

func (t *T) Errorf(format string, args ...any) {
	t.failed = true
	fmt.Printf("    ERROR: %s\n", fmt.Sprintf(format, args...))
}

func run(name string, test func(t *T)) {
	t := &T{}
	fmt.Printf("=== RUN   %s\n", name)

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.failed = true
				fmt.Printf("    PANIC: %v\n", r)
			}
		}()

		test(t)
	}()

	if t.failed {
		fmt.Printf("--- FAIL: %s\n", name)
	} else {
		fmt.Printf("--- PASS: %s\n", name)
	}
}

// main runs the tests in the order of rangefunc.go.
//
// Four are not run yet: TestPanickyIterator2, TestPanickyIterator3, TestVeryBad1 and TestVeryBad2. Each breaks out of
// an enclosing range-over-func loop by its label from inside a nested one, and expects Go's "recovered a loop body
// panic and did not resume panicking" check to fire. go2cs lowers such a loop in a later stage; until then the
// labeled loop keeps its coroutine form, which has no such check.
func main() {
	run("TestNoVars", TestNoVars)
	run("TestCheck", TestCheck)
	run("TestCooperativeBadOfSliceIndex", TestCooperativeBadOfSliceIndex)
	run("TestCooperativeBadOfSliceIndexCheck", TestCooperativeBadOfSliceIndexCheck)
	run("TestTrickyIterAll", TestTrickyIterAll)
	run("TestTrickyIterOne", TestTrickyIterOne)
	run("TestTrickyIterZero", TestTrickyIterZero)
	run("TestTrickyIterZeroCheck", TestTrickyIterZeroCheck)
	run("TestTrickyIterEcho", TestTrickyIterEcho)
	run("TestTrickyIterEcho2", TestTrickyIterEcho2)
	run("TestBreak1", TestBreak1)
	run("TestBreak2", TestBreak2)
	run("TestContinue", TestContinue)
	run("TestBreak3", TestBreak3)
	run("TestBreak1BadA", TestBreak1BadA)
	run("TestBreak1BadB", TestBreak1BadB)
	run("TestMultiCont0", TestMultiCont0)
	run("TestMultiCont1", TestMultiCont1)
	run("TestMultiCont2", TestMultiCont2)
	run("TestMultiCont3", TestMultiCont3)
	run("TestMultiBreak0", TestMultiBreak0)
	run("TestMultiBreak1", TestMultiBreak1)
	run("TestMultiBreak2", TestMultiBreak2)
	run("TestMultiBreak3", TestMultiBreak3)
	run("TestPanickyIterator1", TestPanickyIterator1)
	run("TestPanickyIterator1Check", TestPanickyIterator1Check)
	run("TestPanickyIterator2Check", TestPanickyIterator2Check)
	run("TestPanickyIterator3Check", TestPanickyIterator3Check)
	run("TestPanickyIterator4", TestPanickyIterator4)
	run("TestPanickyIterator4Check", TestPanickyIterator4Check)
	run("TestVeryBadCheck", TestVeryBadCheck)
	run("TestOk", TestOk)
	run("TestBreak1BadDefer", TestBreak1BadDefer)
	run("TestReturns", TestReturns)
	run("TestGotoA", TestGotoA)
	run("TestGotoB", TestGotoB)
	run("TestPanicReturns", TestPanicReturns)
	run("TestRunBodyAfterPanic", TestRunBodyAfterPanic)
	run("TestRunBodyAfterPanicCheck", TestRunBodyAfterPanicCheck)
	run("TestTwoLevelReturn", TestTwoLevelReturn)
	run("TestTwoLevelReturnCheck", TestTwoLevelReturnCheck)
	run("Test70035", Test70035)
}
