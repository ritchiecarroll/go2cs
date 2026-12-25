package runner

func RunAll(fs []func() int) int { c := make(chan int); go func() { c <- fs[0]() }(); return <-c }
