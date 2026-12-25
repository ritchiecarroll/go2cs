package lib

import "fmt"

// A function, a variable and a constant named like the framework's namespaces.
func System(n int) string { return fmt.Sprint("fn ", n) }

var Microsoft = []int{1, 2}

const Go = 3

type T struct{ System func(int) int }

func (t T) Microsoft() int { return t.System(Go) }

func Each(f func(int), more ...func(int)) {
	for _, v := range Microsoft {
		f(v)
		for _, m := range more {
			m(v)
		}
	}
}
