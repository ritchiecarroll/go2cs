package lib

type T struct{ A [2]int }

func (T) Arr(a [2]int) [3]string               { return [3]string{} }
func (T) Dir(a <-chan int) chan<- string       { return nil }
func (*T) Ptr(a *[2]int) map[[2]int]<-chan int { return nil }
