package main

import (
	"fmt"
	"reflect"
)

type quad [4]int32

type qs []quad

func row(name string, f func() (reflect.Type, reflect.Type, reflect.Type)) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-18s panic: %v\n", name, r)
		}
	}()
	tf, body, want := f()
	fmt.Printf("%-18s TypeFor==built %-5v body==built %-5v TypeFor==body %-5v %s\n", name, tf == want, body == want, tf == body, tf.String())
}

func main() {
	q := reflect.TypeOf(quad{})
	row("[]quad", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[[]quad](), reflect.TypeOf((*[]quad)(nil)).Elem(), reflect.SliceOf(q)
	})
	row("*quad", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[*quad](), reflect.TypeOf((**quad)(nil)).Elem(), reflect.PointerTo(q)
	})
	row("map[string]quad", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[map[string]quad](), reflect.TypeOf((*map[string]quad)(nil)).Elem(), reflect.MapOf(reflect.TypeOf(""), q)
	})
	row("chan quad", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[chan quad](), reflect.TypeOf((*chan quad)(nil)).Elem(), reflect.ChanOf(reflect.BothDir, q)
	})
	row("[][]quad", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[[][]quad](), reflect.TypeOf((*[][]quad)(nil)).Elem(), reflect.SliceOf(reflect.SliceOf(q))
	})
	row("qs (named slice)", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[qs](), reflect.TypeOf((*qs)(nil)).Elem(), reflect.TypeOf(qs(nil))
	})
	row("quad", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[quad](), reflect.TypeOf((*quad)(nil)).Elem(), q
	})
	row("[]int32 control", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[[]int32](), reflect.TypeOf((*[]int32)(nil)).Elem(), reflect.SliceOf(reflect.TypeOf(int32(0)))
	})
	row("[]quad via value", func() (reflect.Type, reflect.Type, reflect.Type) {
		return reflect.TypeFor[[]quad](), reflect.TypeOf([]quad{}), reflect.TypeOf([]quad(nil))
	})
}
