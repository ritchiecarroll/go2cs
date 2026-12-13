// aotprobe-reflect: the reflect calls that make a .NET generic type at run time, run one case per process.
//
// docs/KnownIssues.md, "Under Native AOT, reflect.New, MakeChan and MakeMap can exit with status 2 for a type
// built at run time", cites this probe. expected.txt gives, per case, go run's line and what a Native AOT publish
// prints: the same line, or exit 2 ("is missing native code or metadata"). Under the JIT every case prints go's
// line. Nothing runs it automatically (P5-AOTPROBE-WIRE, post-.5). By hand, from a go2cs clone:
//
//	go2cs -go2cspath <clone>/src <clone>/src/tests/GolibTests/testdata/aotprobe-reflect <scratch>
//	dotnet publish <scratch>/aotprobe.csproj -c Release -r linux-x64 -p:PublishAot=true \
//	    -p:PublishReadyToRun=false -p:PublishSingleFile=false -p:GoTargetOS=linux -p:go2csPath=<clone>/src/ \
//	    -o <scratch>/aot
//	for n in 1 2 3 4 5 6 7 8 9; do <scratch>/aot/aotprobe $n; echo "rc=$?"; done
//
// The struct types are never spelled in the program as a pointer, array, channel or map, which is the case the
// limitation is about; the pointer cases are the controls.
package main

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
)

type pt struct {
	A int32
	B int16
}

type qt struct {
	X float32
	Y int8
}

func run(n int) {
	q := reflect.TypeOf(qt{})
	switch n {
	case 1:
		v := reflect.New(q)
		fmt.Println(n, "New qt", v.Type(), v.Elem().Field(1).Int())
	case 2:
		t := reflect.ArrayOf(3, q)
		fmt.Println(n, "New ArrayOf qt", t, reflect.New(t).Elem().Len())
	case 3:
		t := reflect.ChanOf(reflect.BothDir, q)
		fmt.Println(n, "MakeChan qt", t, reflect.MakeChan(t, 1).Cap())
	case 4:
		t := reflect.ChanOf(reflect.BothDir, reflect.TypeOf(""))
		fmt.Println(n, "MakeChan string", t, reflect.MakeChan(t, 2).Cap())
	case 5:
		t := reflect.MapOf(q, reflect.TypeOf(pt{}))
		m := reflect.MakeMap(t)
		m.SetMapIndex(reflect.ValueOf(qt{1, 1}), reflect.ValueOf(pt{2, 2}))
		fmt.Println(n, "MakeMap qt->pt", t, m.Len())
	case 6:
		t := reflect.MapOf(reflect.PointerTo(q), reflect.TypeOf(""))
		fmt.Println(n, "MakeMap *qt->string", t, reflect.MakeMap(t).Len())
	case 7:
		v := reflect.New(reflect.PointerTo(q))
		fmt.Println(n, "control New *qt", v.Type(), v.Elem().IsNil())
	case 8:
		t := reflect.MapOf(reflect.TypeOf(""), reflect.PointerTo(q))
		c := reflect.ChanOf(reflect.BothDir, reflect.PointerTo(q))
		fmt.Println(n, "control MakeMap string->*qt, MakeChan *qt", reflect.MakeMap(t).Len(), reflect.MakeChan(c, 3).Cap())
	case 9:
		fmt.Println(n, "control types only", reflect.PointerTo(q), reflect.ArrayOf(2, q), reflect.SliceOf(q),
			reflect.ChanOf(reflect.RecvDir, q), reflect.MapOf(q, q))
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
