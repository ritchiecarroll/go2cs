package runner

func Direct(f func() int) int { c := make(chan int); go func() { c <- f() }(); return <-c }
