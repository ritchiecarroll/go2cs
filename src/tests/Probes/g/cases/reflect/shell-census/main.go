// ShellAccessorCensus (scratch, never tracked): each reflect accessor, read over a named type of another package,
// through three arms: "direct" (the value itself, the control), "va" (a static conversion to an interface, the
// value adapter or the pointer adapter), "sh" (an any-to-interface assertion, the structural shell) and "er"
// (a static conversion to error, the error carrier). One
// probe per process (os.Args: arm kind probe), so a crash in one does not hide the others; "list" prints every
// triple.
package main

import (
	"fmt"
	"os"
	"reflect"

	"ShellAccessorCensus/typelib"
)

type namer interface {
	Name() string
}

type probe struct {
	name string
	run  func(a any) string
}

func viaAny(a any) namer {
	return a.(namer)
}

var arms = []string{"direct", "va", "sh", "er"}

var kinds = []string{"int", "uint", "float", "bool", "string", "complex", "slice", "array", "map", "chan", "func",
	"struct", "ptr", "nilslice", "nilmap", "nilchan", "nilfunc", "nilptr"}

func concrete(kind string) any {
	switch kind {
	case "int":
		return typelib.Count(7)
	case "uint":
		return typelib.Size(8)
	case "float":
		return typelib.Ratio(1.5)
	case "bool":
		return typelib.Flag(true)
	case "string":
		return typelib.Label("hey")
	case "complex":
		return typelib.Phase(complex(1, 2))
	case "slice":
		return typelib.NewList()
	case "array":
		return typelib.NewTrio()
	case "map":
		return typelib.NewDict()
	case "chan":
		return typelib.NewPipe()
	case "func":
		return typelib.NewStep()
	case "struct":
		return typelib.NewMark()
	case "ptr":
		return typelib.NewBox()
	case "nilslice":
		return typelib.List(nil)
	case "nilmap":
		return typelib.Dict(nil)
	case "nilchan":
		return typelib.Pipe(nil)
	case "nilfunc":
		return typelib.Step(nil)
	case "nilptr":
		return (*typelib.Box)(nil)
	}
	return nil
}

func static(kind string) namer {
	var n namer
	switch kind {
	case "int":
		n = typelib.Count(7)
	case "uint":
		n = typelib.Size(8)
	case "float":
		n = typelib.Ratio(1.5)
	case "bool":
		n = typelib.Flag(true)
	case "string":
		n = typelib.Label("hey")
	case "complex":
		n = typelib.Phase(complex(1, 2))
	case "slice":
		n = typelib.NewList()
	case "array":
		n = typelib.NewTrio()
	case "map":
		n = typelib.NewDict()
	case "chan":
		n = typelib.NewPipe()
	case "func":
		n = typelib.NewStep()
	case "struct":
		n = typelib.NewMark()
	case "ptr":
		n = typelib.NewBox()
	case "nilslice":
		n = typelib.List(nil)
	case "nilmap":
		n = typelib.Dict(nil)
	case "nilchan":
		n = typelib.Pipe(nil)
	case "nilfunc":
		n = typelib.Step(nil)
	case "nilptr":
		n = (*typelib.Box)(nil)
	}
	return n
}

func asError(kind string) error {
	var n error
	switch kind {
	case "int":
		n = typelib.CountE(7)
	case "uint":
		n = typelib.SizeE(8)
	case "float":
		n = typelib.RatioE(1.5)
	case "bool":
		n = typelib.FlagE(true)
	case "string":
		n = typelib.LabelE("hey")
	case "complex":
		n = typelib.PhaseE(complex(1, 2))
	case "slice":
		n = typelib.NewListE()
	case "array":
		n = typelib.NewTrioE()
	case "map":
		n = typelib.NewDictE()
	case "chan":
		n = typelib.NewPipeE()
	case "func":
		n = typelib.NewStepE()
	case "struct":
		n = typelib.NewMarkE()
	case "ptr":
		n = typelib.NewBoxE()
	case "nilslice":
		n = typelib.ListE(nil)
	case "nilmap":
		n = typelib.DictE(nil)
	case "nilchan":
		n = typelib.PipeE(nil)
	case "nilfunc":
		n = typelib.StepE(nil)
	case "nilptr":
		n = (*typelib.BoxE)(nil)
	}
	return n
}

func build(arm string, kind string) any {
	switch arm {
	case "direct":
		return concrete(kind)
	case "va":
		var a any = static(kind)
		return a
	case "sh":
		var a any = viaAny(concrete(kind))
		return a
	case "er":
		var a any = asError(kind)
		return a
	}
	return nil
}

func fmtv(a any) string {
	return fmt.Sprintf("%v", a)
}

var common = []probe{
	{"kind", func(a any) string { return reflect.ValueOf(a).Kind().String() }},
	{"type", func(a any) string { return reflect.ValueOf(a).Type().String() }},
	{"iface", func(a any) string { return reflect.ValueOf(a).Interface().(namer).Name() }},
	{"ifaceT", func(a any) string { return fmt.Sprintf("%T", reflect.ValueOf(a).Interface()) }},
	{"nummethod", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).NumMethod()) }},
	{"method", func(a any) string { return reflect.ValueOf(a).MethodByName("Name").Call(nil)[0].String() }},
	{"iszero", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).IsZero()) }},
	{"same", func(a any) string { return fmt.Sprint(reflect.ValueOf(a) == reflect.ValueOf(a)) }},
	{"setslot", func(a any) string {
		var slot namer
		reflect.ValueOf(&slot).Elem().Set(reflect.ValueOf(a))
		return slot.Name()
	}},
	{"setany", func(a any) string {
		var slot any
		reflect.ValueOf(&slot).Elem().Set(reflect.ValueOf(a))
		return fmt.Sprintf("%T", slot)
	}},
	{"deep", func(a any) string { return fmt.Sprint(reflect.DeepEqual(a, a)) }},
}

func byKind(kind string) []probe {
	switch kind {
	case "int":
		return []probe{
			{"Int", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Int()) }},
			{"CanInt", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).CanInt()) }},
			{"Convert", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Convert(reflect.TypeOf(0)).Int()) }},
			{"fmtd", func(a any) string { return fmt.Sprintf("%d", a) }},
			{"fmtv", fmtv},
		}
	case "uint":
		return []probe{
			{"Uint", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Uint()) }},
			{"fmtv", fmtv},
		}
	case "float":
		return []probe{
			{"Float", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Float()) }},
			{"fmtv", fmtv},
		}
	case "bool":
		return []probe{
			{"Bool", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Bool()) }},
			{"fmtv", fmtv},
		}
	case "string":
		return []probe{
			{"String", func(a any) string { return reflect.ValueOf(a).String() }},
			{"Len", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Len()) }},
			{"Index", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Index(0).Uint()) }},
			{"fmtv", fmtv},
		}
	case "complex":
		return []probe{
			{"Complex", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Complex()) }},
			{"fmtv", fmtv},
		}
	case "slice":
		return []probe{
			{"Len", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Len()) }},
			{"Cap", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Cap()) }},
			{"Index", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Index(1).Int()) }},
			{"Slice", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Slice(1, 3).Len()) }},
			{"IsNil", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).IsNil()) }},
			{"Append", func(a any) string {
				return fmt.Sprint(reflect.Append(reflect.ValueOf(a), reflect.ValueOf(4)).Len())
			}},
			{"fmtv", fmtv},
		}
	case "array":
		return []probe{
			{"Len", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Len()) }},
			{"Index", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Index(1).Int()) }},
			{"fmtv", fmtv},
		}
	case "map":
		return []probe{
			{"Len", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Len()) }},
			{"MapKeys", func(a any) string { return fmt.Sprint(len(reflect.ValueOf(a).MapKeys())) }},
			{"MapIndex", func(a any) string {
				return fmt.Sprint(reflect.ValueOf(a).MapIndex(reflect.ValueOf("a")).Int())
			}},
			{"MapRange", func(a any) string {
				count := 0
				sum := int64(0)
				it := reflect.ValueOf(a).MapRange()
				for it.Next() {
					count++
					sum += it.Value().Int()
				}
				return fmt.Sprint(count, sum)
			}},
			{"IsNil", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).IsNil()) }},
			{"fmtv", fmtv},
		}
	case "chan":
		return []probe{
			{"Len", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Len()) }},
			{"Cap", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Cap()) }},
			{"IsNil", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).IsNil()) }},
			{"Recv", func(a any) string {
				x, ok := reflect.ValueOf(a).Recv()
				return fmt.Sprint(x.Int(), ok)
			}},
		}
	case "func":
		return []probe{
			{"IsNil", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).IsNil()) }},
			{"Call", func(a any) string {
				out := reflect.ValueOf(a).Call([]reflect.Value{reflect.ValueOf(1)})
				return fmt.Sprint(out[0].Int())
			}},
		}
	case "struct":
		return []probe{
			{"NumField", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).NumField()) }},
			{"Field", func(a any) string { return reflect.ValueOf(a).Field(0).String() }},
			{"fmtv", fmtv},
		}
	case "nilslice", "nilmap", "nilchan":
		return []probe{
			{"IsNil", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).IsNil()) }},
			{"Len", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Len()) }},
			{"fmtv", fmtv},
		}
	case "nilfunc", "nilptr":
		return []probe{
			{"IsNil", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).IsNil()) }},
			{"fmtv", fmtv},
		}
	case "ptr":
		return []probe{
			{"IsNil", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).IsNil()) }},
			{"Elem", func(a any) string { return reflect.ValueOf(a).Elem().Kind().String() }},
			{"ElemField", func(a any) string { return reflect.ValueOf(a).Elem().Field(0).String() }},
			{"Pointer", func(a any) string { return fmt.Sprint(reflect.ValueOf(a).Pointer() != 0) }},
		}
	}
	return nil
}

func probesFor(kind string) []probe {
	var all []probe
	all = append(all, common...)
	all = append(all, byKind(kind)...)
	return all
}

func runOne(arm string, kind string, p probe) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(arm, kind, p.name, "= PANIC", r)
		}
	}()
	a := build(arm, kind)
	fmt.Println(arm, kind, p.name, "=", p.run(a))
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "list" {
		for _, arm := range arms {
			for _, kind := range kinds {
				for _, p := range probesFor(kind) {
					fmt.Println(arm, kind, p.name)
				}
			}
		}
		return
	}
	if len(os.Args) != 4 {
		fmt.Println("usage: arm kind probe | list")
		return
	}
	for _, p := range probesFor(os.Args[2]) {
		if p.name == os.Args[3] {
			runOne(os.Args[1], os.Args[2], p)
			return
		}
	}
	fmt.Println("no probe")
}
