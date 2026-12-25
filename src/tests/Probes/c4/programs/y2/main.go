package main

import "fmt"

type id int

func (i id) String() string { return fmt.Sprintf("id%d", int(i)) }

type Num interface{ ~int | ~int64 | ~float64 }
type NumStr interface {
	Num
	fmt.Stringer
}
type Total[N Num] struct{ Sum N }

func (t *Total[N]) Add(n N) { t.Sum += n }
func SumOf[N NumStr](ns ...N) *Total[N] {
	t := &Total[N]{}
	for _, n := range ns {
		t.Add(n)
	}
	return t
}

func main() { fmt.Println(SumOf(id(2), id(5)).Sum) }
