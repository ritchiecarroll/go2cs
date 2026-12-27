// Regression test: runtime.Goexit terminates ONLY the calling goroutine, and it does so the way
// Go specifies — every deferred call of that goroutine runs, across frames, and recover() inside
// those defers returns nil because a Goexit is not a panic and a defer cannot cancel it.
//
// The managed shape is a golib GoexitException: deliberately NOT a PanicException, so recover()
// (whose implementation keys on PanicException) is blind to it BY CONSTRUCTION, while GoFunc's
// finally-based defer machinery still pops the defer stack during the unwind. The goroutine root
// (golib.Goroutine) swallows it, ending that goroutine and no other — a PanicException reaching
// the same point keeps its process-killing path (guarded separately by GoroutinePanicExitCode).
//
// Deterministic by construction: no sleeps and no timing. Every cross-goroutine hand-off is
// ordered by the channel operations themselves, and the exiting goroutine's log lines are drained
// only after its last defer (close(done)) has run.
package main

import (
	"fmt"
	"runtime"
)

// exitFromHelper proves the unwind crosses FRAMES: this frame's own defer runs on the way out,
// and control never returns to the caller.
func exitFromHelper(log chan<- string) {
	defer func() { log <- "helper defer ran" }()

	log <- "helper calling runtime.Goexit"
	runtime.Goexit()
	log <- "helper resumed (UNREACHABLE)"
}

func main() {
	log := make(chan string, 16)
	done := make(chan struct{})

	go func() {
		// Registered first, so it runs LAST — and it is what releases main.
		defer close(done)

		defer func() {
			log <- "goroutine defer 2 ran"
		}()

		defer func() {
			// The load-bearing property: a Goexit is invisible to recover().
			if recover() == nil {
				log <- "recover() during Goexit returned nil"
			} else {
				log <- "recover() during Goexit returned a value (WRONG)"
			}
			log <- "goroutine defer 1 ran"
		}()

		exitFromHelper(log)
		log <- "goroutine resumed (UNREACHABLE)"
	}()

	<-done

	close(log)
	for line := range log {
		fmt.Println(line)
	}

	// No other goroutine was affected: the runtime is still running and still schedules them.
	after := make(chan string)
	go func() { after <- "a later goroutine still runs" }()
	fmt.Println(<-after)

	fmt.Println("main continues past the exited goroutine")

	recoveredFurtherOut()
}

// A panic does not end a Goexit. Go's recovery never jumps past a pending Goexit (runtime/panic.go, func recovery): when a
// deferred call that a Goexit runs panics, and a function further out recovers that panic, the goroutine still runs its
// remaining deferred calls and ends. Each arm runs on a goroutine of its own and logs what ran; "returned" at its end means
// that the goroutine went on after the call.
func recoveredFurtherOut() {
	arms := []struct {
		name string
		run  func(log func(string))
	}{
		{"the caller recovers", callerRecovers},
		{"the caller has more deferred calls", moreDeferredCalls},
		{"a frame in between replaces the panic", panicReplaced},
		{"the recovering call panics itself", recoveringCallPanics},
		{"the panic leaves a deferred call", leavesADeferredCall},
		{"the Goexit replaced a panic", goexitReplacedAPanic},
		{"a run-time error in the deferred call", runtimeErrorDeferred},
		{"recovered inside the deferred call", recoveredInside},
		{"the function that called Goexit recovers", ownFrameRecovers},
		{"no Goexit", noGoexit},
		{"an iterator recovers the loop body's panic", iteratorRecovers},
		{"an iterator replaces the loop body's panic", iteratorReplaces},
		{"an iterator panics as the loop body exits", iteratorPanics},
	}

	for _, arm := range arms {
		var lines []string
		done := make(chan struct{})

		go func() {
			defer close(done)
			defer func() { lines = append(lines, fmt.Sprint("root: recover() = ", recover())) }()

			arm.run(func(line string) { lines = append(lines, line) })
			lines = append(lines, "returned")
		}()

		<-done
		fmt.Printf("%s: %q\n", arm.name, lines)
	}
}

func exitThenPanic(value string) {
	defer func() { panic(value) }()
	runtime.Goexit()
}

func recoverAndLog(log func(string), who string) {
	log(fmt.Sprint(who, " recovered ", recover()))
}

func callerRecovers(log func(string)) {
	func() {
		defer func() { log(fmt.Sprint("recovered ", recover())) }()
		exitThenPanic("x")
		log("after exitThenPanic")
	}()
	log("after the caller")
}

func moreDeferredCalls(log func(string)) {
	defer recoverAndLog(log, "outermost")
	func() {
		defer recoverAndLog(log, "last")
		defer func() {
			// A panic of this call's own, recovered in it: the call goes on.
			func() {
				defer recoverAndLog(log, "own")
				panic("y")
			}()
			log("the deferred call goes on")
		}()
		defer recoverAndLog(log, "first")
		exitThenPanic("x")
	}()
	log("after the caller")
}

func panicReplaced(log func(string)) {
	defer recoverAndLog(log, "caller")
	func() {
		defer func() { panic("second") }()
		exitThenPanic("first")
	}()
	log("after the replaced panic")
}

func recoveringCallPanics(log func(string)) {
	defer recoverAndLog(log, "caller")
	func() {
		defer func() {
			recoverAndLog(log, "not the deferred call:")
			panic(fmt.Sprint("again ", recover()))
		}()
		exitThenPanic("x")
	}()
	log("after the second panic")
}

func leavesADeferredCall(log func(string)) {
	func() {
		defer recoverAndLog(log, "earlier deferred call")
		defer exitThenPanic("from a deferred call")
		log("body")
	}()
	log("after the function that defers it")
}

func goexitReplacedAPanic(log func(string)) {
	func() {
		defer recoverAndLog(log, "caller")
		func() {
			defer func() { panic("third") }()
			defer runtime.Goexit()
			panic("first")
		}()
	}()
	log("after the caller")
}

func runtimeErrorDeferred(log func(string)) {
	func() {
		defer recoverAndLog(log, "caller")
		func() {
			var none []int
			defer func() { log(fmt.Sprint(none[len(none)])) }()
			runtime.Goexit()
		}()
	}()
	log("after the caller")
}

func recoveredInside(log func(string)) {
	defer log("deferred by the function")
	defer func() {
		func() {
			defer recoverAndLog(log, "inside")
			panic("z")
		}()
		log("the deferred call goes on")
	}()
	runtime.Goexit()
	log("after Goexit")
}

func ownFrameRecovers(log func(string)) {
	func() {
		defer recoverAndLog(log, "itself")
		defer func() { panic("x") }()
		runtime.Goexit()
	}()
	log("after the function")
}

func noGoexit(log func(string)) {
	func() {
		defer recoverAndLog(log, "caller")
		func() {
			defer func() { panic("second") }()
			panic("first")
		}()
	}()
	log("after the caller")
}

// The three loops below hold a defer, so each is converted to a foreach over an iterator on a goroutine of its own.
func iteratorRecovers(log func(string)) {
	seq := func(yield func(int) bool) {
		defer recoverAndLog(log, "iterator")
		yield(1)
		log("after yield")
	}
	func() {
		defer recoverAndLog(log, "caller")
		for v := range seq {
			defer log(fmt.Sprint("deferred in the body ", v))
			exitThenPanic("x")
		}
		log("after the loop")
	}()
	log("after the caller")
}

func iteratorReplaces(log func(string)) {
	seq := func(yield func(int) bool) {
		defer func() { panic("from the iterator") }()
		yield(1)
	}
	func() {
		defer recoverAndLog(log, "caller")
		for v := range seq {
			defer log(fmt.Sprint("deferred in the body ", v))
			exitThenPanic("x")
		}
	}()
	log("after the caller")
}

func iteratorPanics(log func(string)) {
	seq := func(yield func(int) bool) {
		defer func() { panic("from the iterator") }()
		yield(1)
	}
	func() {
		defer recoverAndLog(log, "caller")
		for v := range seq {
			defer log(fmt.Sprint("deferred in the body ", v))
			runtime.Goexit()
		}
	}()
	log("after the caller")
}
