package main

import "fmt"

// ConditionFunc is a named func type, so its C# form is a declared delegate that a
// lambda's natural Func<...> type never converts to.
type ConditionFunc func() (bool, error)

type Pred func(int) bool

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
}
