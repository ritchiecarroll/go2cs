package runner

func Starter() func(func() int) int { return func(f func() int) int { c := make(chan int); go func() { c <- f() }(); return <-c } }
