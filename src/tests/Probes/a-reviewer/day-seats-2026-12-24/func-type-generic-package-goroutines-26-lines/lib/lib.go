// Package lib hands out func values and containers of them, typed in another package.
package lib

type Handler struct {
	Two   func([2]int) int
	Three func([3]int) int
	Recv  func(<-chan int) int
	Send  func(chan<- int) int
	Plain func(int) int
}

func New() *Handler {
	return &Handler{
		Two:   func(a [2]int) int { return a[1] },
		Three: func(a [3]int) int { return a[2] },
		Recv:  func(c <-chan int) int { return cap(c) },
		Send:  func(c chan<- int) int { return cap(c) },
		Plain: func(i int) int { return i },
	}
}

func Two() func([2]int) int        { return func(a [2]int) int { return a[0] } }
func Three() func([3]int) int      { return func(a [3]int) int { return a[0] } }
func AnyTwo() any                  { return Two() }
func AnyNilTwo() any               { var f func([2]int) int; return f }
func Twos() []func([2]int) int     { return []func([2]int) int{Two(), nil} }
func ByName() map[string]any       { return map[string]any{"two": Two(), "three": Three()} }
func Is2(x any) bool               { _, ok := x.(func([2]int) int); return ok }
func Is3(x any) bool               { _, ok := x.(func([3]int) int); return ok }
func Apply(f func([2]int) int) int { return f([2]int{4, 5}) }
