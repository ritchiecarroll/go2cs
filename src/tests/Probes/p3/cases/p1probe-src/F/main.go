// P3 probe F: a method beside the pointer term and comparable.
package main

import "fmt"

type N int

type NP *N

type holder struct{ n int }

func (h *holder) Name() string { return "h" }

func withMethod[T interface {
	*holder
	comparable
	Name() string
}](p T) string {
	if p == nil {
		return "nil"
	}

	return p.Name()
}

func main() {
	fmt.Println(withMethod(&holder{1}), withMethod[*holder](nil))
}
