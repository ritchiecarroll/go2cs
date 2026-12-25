// Package-level functions, variables and constants named like C# keywords and .NET names.
package main

import "fmt"

var class = 1
var object = "obj"
var this, base = 2, 3
var null *int
var value = []int{4}
var Console = "console var"
var String = func(i int) string { return fmt.Sprint("S", i) }
var Math = struct{ Pi int }{3}
var args = []string{"a"}
var Main = "Main var"
var Program = 5
var go2cs = 6
var builtin = 7

const void = 8
const (
	checked = iota + 1
	unchecked
	fixed
)

func namespace() int       { return 9 }
func using(x int) int      { return x + 1 }
func typeof(x any) string  { return fmt.Sprintf("%T", x) }
func nameof(x any) string  { return "name" }
func sizeof(x any) int     { return 4 }
func lock(f func())        { f() }
func throw(s string)       { panic(s) }
func operator() string     { return "op" }
func ToString() string     { return "pkg ToString" }
func Equals(a, b int) bool { return a != b }
func GetType() string      { return "pkg GetType" }
func Dispose()             {}
func internal() int        { return 10 }
func public() int          { return 11 }
func static() int          { return 12 }
func main_() string        { return "main_" }
func init_() string        { return "init_" }

func main() {
	defer func() { fmt.Println("recovered", recover()) }()
	n := 0
	lock(func() { n++ })
	fmt.Println(class, object, this, base, null == nil, value, Console, String(1), Math.Pi, args, Main, Program, go2cs, builtin, void, checked, unchecked, fixed)
	fmt.Println(namespace(), using(1), typeof(1.5), nameof(1), sizeof(1), n, operator(), ToString(), Equals(1, 1), GetType(), internal(), public(), static(), main_(), init_())
	Dispose()
	throw("thrown")
}
