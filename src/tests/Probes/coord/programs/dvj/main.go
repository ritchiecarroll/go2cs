package main

import "fmt"

type T struct{ N int }

func (t T) A(v ...any) {
	for _, x := range v {
		s, ok := x.(string)
		fmt.Printf("A %d %T %q %v; ", t.N, x, s, ok)
		switch x := x.(type) {
		case string:
			fmt.Print("string ", len(x))
		case int:
			fmt.Print("int ", x)
		case rune:
			fmt.Print("rune ", x)
		case float64:
			fmt.Print("float ", x)
		default:
			fmt.Printf("other %T", x)
		}
		fmt.Println(x == any("xy"))
	}
}
func (t T) L(v ...string) { fmt.Println("L", t.N, v, len(v[0])) }
func (t T) O(x any)       { s, ok := x.(string); fmt.Println("O", s, ok) }
func (t T) M(m map[string]any, k string, v ...any) {
	m[k] = v[0]
	_, ok := m[k].(string)
	fmt.Println("M", m, ok)
}

const both = "x" + "y"

type I interface{ A(v ...any) }

func main() {
	t := T{1}
	var i I = t
	func() { defer t.A("x"+"y", both, both+"z", "é"+"\xff") }()
	func() { defer t.L("x"+"y", both, both+"z") }()
	func() { defer t.O("x" + "y") }()
	func() { defer t.O(both) }()
	func() { defer t.M(map[string]any{}, "k"+"1", "x"+"y") }()
	func() { defer i.A("x"+"y", 1+2, 'a'+1, 1.5*2, 'c') }()
	func() { defer (&t).A("x"+"y", 7) }()
	func() { defer t.A(fmt.Sprint("x")+"y", 1<<3) }()
	done := make(chan bool)
	go func() { t.A("x" + "y"); done <- true }()
	<-done
	go G{done}.Send("x"+"y", 'a'+1)
	<-done
}

type G struct{ c chan bool }

func (g G) Send(v ...any) {
	_, ok := v[0].(string)
	_, r := v[1].(rune)
	fmt.Println("Send", ok, r)
	g.c <- true
}
