package main

import (
	"fmt"

	lib "go/dflib"
)

// ConditionFunc is a named func type, so its C# form is a declared delegate that a
// lambda's natural Func<...> type never converts to.
type ConditionFunc func() (bool, error)

type Pred func(int) bool

// Check is a generic named func type; a parameter of an instantiation casts to Check<nint>.
type Check[T any] func(T) bool

type poller struct{ name string }

func (p poller) run(c ConditionFunc, done chan struct{}) {
	ok, err := c()
	fmt.Println(p.name, ok, err)
	close(done)
}

func poll(n int, c ConditionFunc, done chan struct{}) {
	ok, err := c()
	fmt.Println("poll", n, ok, err)
	close(done)
}

func pollPlain(c func() (bool, error), done chan struct{}) {
	ok, err := c()
	fmt.Println("plain", ok, err)
	close(done)
}

func test(p Pred, x int, done chan struct{}) {
	fmt.Println("pred", x, p(x))
	close(done)
}

func runCheck(c Check[int], done chan struct{}) {
	fmt.Println("check", c(4))
	close(done)
}

func all(done chan struct{}, fs ...ConditionFunc) {
	for i, f := range fs {
		ok, err := f()
		fmt.Println("all", i, ok, err)
	}
	close(done)
}

func report(c ConditionFunc) {
	ok, _ := c()
	fmt.Println("deferred", ok)
}

func main() {
	done := make(chan struct{})
	go poll(1, func() (bool, error) { return true, nil }, done)
	<-done

	done = make(chan struct{})
	go pollPlain(func() (bool, error) { return false, nil }, done)
	<-done

	done = make(chan struct{})
	go test(func(i int) bool { return i > 2 }, 3, done)
	<-done

	done = make(chan struct{})
	p := poller{"method"}
	go p.run(func() (bool, error) { return true, fmt.Errorf("e%d", 7) }, done)
	<-done

	func() {
		defer report(func() (bool, error) { return true, nil })
		fmt.Println("body")
	}()

	// A named func type from another package, at go and at defer.
	done = make(chan struct{})
	go lib.Poll("lib go", func() (bool, error) { return true, nil }, done)
	<-done

	func() {
		d := make(chan struct{})
		defer lib.Poll("lib defer", func() (bool, error) { return false, nil }, d)
		fmt.Println("lib body")
	}()

	// A foreign named result type, through a named and an unnamed parameter.
	done = make(chan struct{})
	go lib.Report(func() lib.Status { return 3 }, done)
	<-done

	done = make(chan struct{})
	go lib.ReportPlain(func() lib.Status { return 5 }, done)
	<-done

	// An instantiated generic named func type.
	done = make(chan struct{})
	go runCheck(func(i int) bool { return i%2 == 0 }, done)
	<-done

	// A variadic named func parameter: each element is a literal.
	done = make(chan struct{})
	go all(done, func() (bool, error) { return true, nil }, func() (bool, error) { return false, nil })
	<-done

	// The same unnamed literal at a PLAIN call: no go or defer, so no stated return type.
	pollPlain(func() (bool, error) { return false, nil }, make(chan struct{}))
}
