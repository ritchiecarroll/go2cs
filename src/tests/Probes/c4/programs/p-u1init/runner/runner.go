package runner

type Task struct{ F func() int }

func Run(t Task) int       { c := make(chan int); go func() { c <- t.F() }(); return <-c }
func RunAll(fs []func() int) int { c := make(chan int); go func() { c <- fs[0]() }(); return <-c }
func RunJob(j interface{ Do() int }) int { c := make(chan int); go func() { c <- j.Do() }(); return <-c }
func Starter() func(func() int) int { return func(f func() int) int { c := make(chan int); go func() { c <- f() }(); return <-c } }
func Direct(f func() int) int { c := make(chan int); go func() { c <- f() }(); return <-c }
