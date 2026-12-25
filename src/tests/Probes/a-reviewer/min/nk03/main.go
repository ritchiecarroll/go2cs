// Types named like C# keywords and like .NET types.
package main

import "fmt"

type object struct{ v int }
type class struct{ o object }
type String struct{ s string }
type Object interface{ Get() int }
type Console struct{}
type Exception struct{ msg string }
type Type int
type Action func() string
type Func func(int) int
type Task struct{ id int }
type List []int
type Dictionary map[string]int
type Span [2]int
type Int32 int32
type Math struct{}
type System struct{ Console Console }
type Array [3]int
type Nullable *int
type Tuple struct{ Item1, Item2 int }
type Attribute string
type Delegate func()
type Enum uint8
type ValueType struct{}
type void struct{}
type decimal float64
type double float32
type long int8
type char string

func (o object) Get() int                 { return o.v }
func (Console) WriteLine(s string) string { return "go:" + s }
func (e Exception) Error() string         { return e.msg }
func (Math) Max(a, b int) int             { return a - b }
func (t Type) String() string             { return fmt.Sprint("Type", int(t)) }

func main() {
	var o Object = object{3}
	c := class{object{4}}
	var err error = Exception{"boom"}
	var sys System
	var a Action = func() string { return "act" }
	var f Func = func(i int) int { return i + 1 }
	var l long = 127
	l++
	var d double = 1.0 / 3
	fmt.Println(o.Get(), c.o.v, String{"s"}, err, sys.Console.WriteLine("x"), Console{}.WriteLine("y"), Math{}.Max(1, 2), Type(3), a(), f(1), Task{1}, List{1, 2}, Dictionary{"k": 1}, Span{1, 2}, Int32(7), Array{1}, Tuple{1, 2}, Attribute("at"), Enum(255), ValueType{}, void{}, decimal(2.5), d, l, char("c"))
	fmt.Println(fmt.Sprintf("%T %T %T %T %T %T %T %T", o, c, String{}, err, a, l, d, Nullable(nil)))
}
