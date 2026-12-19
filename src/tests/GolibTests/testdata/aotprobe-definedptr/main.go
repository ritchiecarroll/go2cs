// aotprobe-definedptr: the reflect calls that make a .NET generic type at run time, over a DEFINED POINTER element
// (type PT *int), run one case per process.
//
// docs/KnownIssues.md, "Under Native AOT, reflect.New, MakeSlice, MakeChan and MakeMap can exit with status 2 for a
// type built at run time", cites this probe beside aotprobe-reflect. A defined pointer type is a struct over its box,
// a .NET value type, so its array, slice, map and channel are value-type instantiations that a Native AOT image has
// only when compiled code uses them. expected.txt gives, per case, go run's line and what a Native AOT publish
// prints. Under the JIT every case prints go's line. Nothing runs it automatically. By hand, from a go2cs clone:
//
//	go2cs -go2cspath <clone>/src <clone>/src/tests/GolibTests/testdata/aotprobe-definedptr <scratch>
//	dotnet publish <scratch>/aotprobe.csproj -c Release -r win-x64 -p:PublishAot=true \
//	    -p:PublishReadyToRun=false -p:PublishSingleFile=false -p:go2csPath=<clone>/src/ -o <scratch>/aot
//	for n in 1 2 3 4 5 6 7 8 9 10 11 12; do <scratch>/aot/aotprobe $n; echo "rc=$?"; done
//
// PT and PB are never spelled in the program as an array, slice, channel or map. PW is, as the Known issue's
// workaround says, to show what that workaround reaches. The *int cases are the controls.
package main

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
)

type PT *int

type pair struct{ a, b int }

type PB *pair

// PW's array, channel and map are used in compiled code (the workaround).
type PW *int

var (
	keepArr  [2]PW
	keepChan = make(chan PW, 1)
	keepMap  = map[PW]int{}
)

func newArray(v reflect.Value) string {
	a := reflect.New(reflect.ArrayOf(2, v.Type())).Elem()
	a.Index(1).Set(v)
	return fmt.Sprint(a.Type(), a.Index(0).IsNil(), a.Index(1).Pointer() == v.Pointer())
}

func makeSlice(v reflect.Value) string {
	s := reflect.MakeSlice(reflect.SliceOf(v.Type()), 2, 2)
	s.Index(0).Set(v)
	return fmt.Sprint(s.Type(), s.Index(1).IsNil())
}

func makeMapKey(v reflect.Value) string {
	m := reflect.MakeMap(reflect.MapOf(v.Type(), reflect.TypeOf(0)))
	m.SetMapIndex(v, reflect.ValueOf(5))
	return fmt.Sprint(m.Type(), m.Len(), m.MapIndex(v).Int())
}

func makeMapValue(v reflect.Value) string {
	m := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(""), v.Type()))
	m.SetMapIndex(reflect.ValueOf("k"), v)
	return fmt.Sprint(m.Type(), m.Len())
}

func makeChan(v reflect.Value) string {
	c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, v.Type()), 1)
	c.Send(v)
	got, ok := c.Recv()
	return fmt.Sprint(c.Type(), got.Pointer() == v.Pointer(), ok)
}

func run(n int) {
	x := 3
	pt := reflect.ValueOf(PT(&x))
	pw := reflect.ValueOf(PW(&x))
	ip := reflect.ValueOf(&x)
	pb := reflect.ValueOf(PB(&pair{1, 2}))
	switch n {
	case 1:
		fmt.Println(n, "New ArrayOf PT", newArray(pt))
	case 2:
		fmt.Println(n, "MakeSlice SliceOf PT", makeSlice(pt))
	case 3:
		fmt.Println(n, "MakeMap PT->int", makeMapKey(pt))
	case 4:
		fmt.Println(n, "MakeMap string->PT", makeMapValue(pt))
	case 5:
		fmt.Println(n, "MakeChan PT", makeChan(pt))
	case 6:
		fmt.Println(n, "New ArrayOf PB", newArray(pb))
	case 7:
		fmt.Println(n, "control New ArrayOf *int", newArray(ip))
	case 8:
		fmt.Println(n, "control MakeMap *int->int", makeMapKey(ip))
	case 9:
		fmt.Println(n, "control MakeChan *int", makeChan(ip))
	case 10:
		fmt.Println(n, "workaround MakeMap PW->int", makeMapKey(pw), len(keepMap))
	case 11:
		fmt.Println(n, "workaround MakeChan PW", makeChan(pw), cap(keepChan))
	case 12:
		fmt.Println(n, "workaround New ArrayOf PW", newArray(pw), len(keepArr))
	}
}

func main() {
	for _, a := range os.Args[1:] {
		n, err := strconv.Atoi(a)
		if err != nil {
			fmt.Println("not a case number:", a)
			os.Exit(1)
		}
		run(n)
	}
}
