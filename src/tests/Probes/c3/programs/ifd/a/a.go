package a

type T struct{}

func (T) M(v [2]int) [2]int { return v }

func V() any        { return struct{ V interface{ M([2]int) [2]int } }{T{}} }
func Nil() any      { return struct{ V interface{ P([2]int) } }{} }
func Ret() any      { return struct{ V interface{ R() [2]int } }{} }
func Dir() any      { return struct{ V interface{ D(chan<- int) } }{} }
func Variadic() any { return struct{ V interface{ W(...int) } }{} }

func Slice() any {
	return struct {
		V []interface{ M([2]int) [2]int }
	}{[]interface{ M([2]int) [2]int }{T{}}}
}
