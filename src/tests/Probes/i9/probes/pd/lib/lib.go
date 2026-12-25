package lib

import "fmt"

type Handler func(string) string

func (h Handler) Invoke(s string) string { return "lib<" + h(s) + ">" }
func (h Handler) Target() int            { return 42 }
func (h *Handler) Remove() string        { return "removed " + (*h)("x") }

type Invoker interface{ Invoke(string) string }
type Exception struct{ Code int }

func (e Exception) Error() string { return fmt.Sprint("lib exception ", e.Code) }

type Action func(int)

func (a Action) Invoke(n int) { a(n * 10) }

type Task[T any] struct{ Run func() (T, error) }

func Must[T any](t Task[T]) (r T, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = Exception{7}
		}
	}()
	r, err = t.Run()
	return
}

type Plain func(int) int

func (p Plain) Twice(n int) int { return p(p(n)) }
