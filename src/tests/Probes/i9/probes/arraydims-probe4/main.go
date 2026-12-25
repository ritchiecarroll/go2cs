package main

import (
	"fmt"
	"reflect"
)

type quad [4]int32

type M [2]quad

type holder struct {
	S []quad
	K map[quad]bool
}

// eq prints every pairwise equality among the routes that build one Go type.
func eq(name string, routes ...func() reflect.Type) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-20s panic: %v\n", name, r)
		}
	}()
	ts := make([]reflect.Type, len(routes))
	for i, f := range routes {
		ts[i] = f()
	}
	out := ""
	for i := range ts {
		for j := i + 1; j < len(ts); j++ {
			if ts[i] == ts[j] {
				out += "1"
			} else {
				out += "0"
			}
		}
	}
	fmt.Printf("%-20s %-12s %s\n", name, out, ts[0].String())
}

func shape(name string, t reflect.Type) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-20s panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%-20s %s size=%d len=%d elem=%s elemlen=%d new=%d zero=%d\n", name, t.String(), t.Size(), t.Len(), t.Elem(), t.Elem().Len(),
		reflect.New(t).Elem().Len(), reflect.Zero(t).Len())
}

func main() {
	q := reflect.TypeOf(quad{})
	var nilS []quad
	// routes: TypeFor, typed-nil body, builder, live value, nil value
	eq("[]quad", func() reflect.Type { return reflect.TypeFor[[]quad]() },
		func() reflect.Type { return reflect.TypeOf((*[]quad)(nil)).Elem() },
		func() reflect.Type { return reflect.SliceOf(q) },
		func() reflect.Type { return reflect.TypeOf([]quad{{1}}) },
		func() reflect.Type { return reflect.TypeOf(nilS) })
	eq("[2]quad", func() reflect.Type { return reflect.TypeFor[[2]quad]() },
		func() reflect.Type { return reflect.TypeOf((*[2]quad)(nil)).Elem() },
		func() reflect.Type { return reflect.ArrayOf(2, q) },
		func() reflect.Type { return reflect.TypeOf([2]quad{}) })
	eq("map[quad]bool", func() reflect.Type { return reflect.TypeFor[map[quad]bool]() },
		func() reflect.Type { return reflect.TypeOf((*map[quad]bool)(nil)).Elem() },
		func() reflect.Type { return reflect.MapOf(q, reflect.TypeOf(true)) },
		func() reflect.Type { return reflect.TypeOf(map[quad]bool{{1}: true}) })
	eq("func([]quad)", func() reflect.Type { return reflect.TypeFor[func([]quad)]() },
		func() reflect.Type { return reflect.FuncOf([]reflect.Type{reflect.SliceOf(q)}, nil, false) },
		func() reflect.Type { return reflect.TypeOf(func([]quad) {}) })
	eq("field []quad", func() reflect.Type { return reflect.TypeOf(holder{}).Field(0).Type },
		func() reflect.Type { return reflect.SliceOf(q) },
		func() reflect.Type { return reflect.TypeFor[[]quad]() })
	eq("field map key", func() reflect.Type { return reflect.TypeOf(holder{}).Field(1).Type },
		func() reflect.Type { return reflect.MapOf(q, reflect.TypeOf(true)) })
	eq("M (named of named)", func() reflect.Type { return reflect.TypeFor[M]() },
		func() reflect.Type { return reflect.TypeOf(M{}) },
		func() reflect.Type { return reflect.TypeOf((*M)(nil)).Elem() })
	eq("SliceOf(q).Elem", func() reflect.Type { return reflect.SliceOf(q).Elem() },
		func() reflect.Type { return reflect.TypeFor[[]quad]().Elem() },
		func() reflect.Type { return q })
	shape("M", reflect.TypeFor[M]())
	shape("[2]quad builder", reflect.ArrayOf(2, q))
	shape("[2]quad TypeFor", reflect.TypeFor[[2]quad]())
}
