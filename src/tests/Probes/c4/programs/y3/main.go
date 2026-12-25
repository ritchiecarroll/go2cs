package main

import "fmt"

type id int

func (i id) String() string { return fmt.Sprintf("id%d", int(i)) }

type NumStr interface {
	~int | ~int64 | ~float64
	String() string
}

func SumOf[N NumStr](ns ...N) (t N) {
	for _, n := range ns {
		t += n
	}
	return
}

func main() { fmt.Println(SumOf(id(2), id(5))) }
