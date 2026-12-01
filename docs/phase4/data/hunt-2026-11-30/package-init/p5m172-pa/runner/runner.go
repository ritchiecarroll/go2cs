// Package runner starts goroutines for its callers.
package runner

type Job interface{ Do() int }

type Task struct{ F func() int }

type Group struct{}

// Run starts f on a goroutine and returns what it answers.
func Run(f func() int) int {
	c := make(chan int)
	go func() { c <- f() }()
	return <-c
}

func RunT[T any](f func() T) T {
	c := make(chan T)
	go func() { c <- f() }()
	return <-c
}

func RunJob(j Job) int { return Run(j.Do) }

func RunTask(t Task) int { return Run(t.F) }

func RunAll(fs []func() int) int {
	t := 0
	for _, f := range fs {
		t += Run(f)
	}
	return t
}

func Starter() func(func() int) int { return Run }

var RunVar = Run

func (Group) Go(f func() int) int { return Run(f) }
