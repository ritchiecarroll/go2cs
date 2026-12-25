package locals

import (
	"errors"
	F2 "fmt"
	Math "math"
	Func "strings"
)

var Attribute = "attr"

const Type = 12

func Delegate(f func() int) int { return f() }
func Index(a, b int) (Range int) { Range = a + b; return }

type T struct {
	Action func(int) int
	Object any
}

func (t T) Task(Action int) int { return t.Action(Action) }

func Run() {
	Action := func(System string) string { return Func.ToUpper(System) }
	Console, Enum := 1, []int{1, 2}
	F2.Println(Action("up"), Console, Enum, Math.Sqrt(16), Attribute, Type, Delegate(func() int { return 6 }), Index(1, 2))
	F2.Println(params(func(i int) int { return i + 1 }, errors.New("x"), "s", []func(){func() {}}))
	F2.Println(T{func(i int) int { return i * 3 }, 1}.Task(4), generic(5), generic("g"))
	for Lazy, Tuple := range map[string]int{"k": 1} {
		F2.Println(Lazy, Tuple)
	}
	type Action2 func(int) int
	type Object struct{ Exception error }
	{
		type Exception struct{ n int }
		type Func func() int
		x := Func(func() int { return Exception{8}.n })
		println2(x(), Object{errors.New("o")}.Exception)
	}
	func() {
		type Action struct{ f func() }
		defer func() { r := recover(); println2("rec", r) }()
		Action{func() { panic("p") }}.f()
	}()
Exception:
	for i := 0; ; i++ {
		if i == 2 {
			break Exception
		}
	}
	println2(Action2(func(i int) int { return i })(9))
}

func println2(a ...any) { F2.Println(a...) }

func params(Func func(int) int, Exception error, String string, Array []func()) (Action int, Object error) {
	defer func() {
		if r := recover(); r != nil {
			Object = errors.New(String + " " + Exception.Error())
			Action = Func(1)
		}
	}()
	Array[0]()
	Array[1]()
	return
}

func generic[Action any](Func Action) (Object Action) {
	defer func() { _ = recover() }()
	f := func(Exception Action) Action { return Exception }
	g := func() {}
	g()
	return f(Func)
}
