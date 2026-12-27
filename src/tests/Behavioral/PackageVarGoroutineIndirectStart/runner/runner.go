// Package runner runs what it is given on a goroutine and waits for the answer.
package runner

// Task holds the function to run.
type Task struct{ F func() int }

// Job is a value whose method does the work.
type Job interface{ Do() int }

func run(f func() int) int {
	c := make(chan int)
	go func() { c <- f() }()
	return <-c
}

// RunTask runs the function in t.
func RunTask(t Task) int { return run(t.F) }

// RunJob calls j's method.
func RunJob(j Job) int { return run(j.Do) }

// RunNew calls the method of J's zero value.
func RunNew[J Job]() int {
	var j J
	return run(j.Do)
}

// Starter returns the function that runs one.
func Starter() func(func() int) int { return run }
