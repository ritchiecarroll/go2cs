package runner

func RunJob(j interface{ Do() int }) int { c := make(chan int); go func() { c <- j.Do() }(); return <-c }
