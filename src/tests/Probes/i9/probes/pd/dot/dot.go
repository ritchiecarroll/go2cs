package dot

import (
	"fmt"

	. "pdprobe/lib"
)

func Run() {
	h := Handler(func(s string) string { return s + s })
	fmt.Println(h.Invoke("d"), h.Target(), h.Remove())
	Action(func(n int) { fmt.Println("n", n) }).Invoke(2)
	fmt.Println(Must(Task[int]{func() (int, error) { panic("x") }}))
	fmt.Println(Must(Task[string]{func() (string, error) { return "ok", nil }}))
	f := func(cb func(), g func(int) string) (e error) {
		defer func() {
			if r := recover(); r != nil {
				e = Exception{r.(int)}
			}
		}()
		cb()
		panic(len(g(3)))
	}
	fmt.Println(f(func() {}, func(i int) string { return "abc" }))
}
