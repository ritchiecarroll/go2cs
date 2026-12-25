// reflect.StructOf and reflect.FuncOf over types that only another package can name, where the first type a process
// makes is the one that needs the access: containers of them, types reflect composes from two packages, methods of an
// exported embedded type that take and return them, several goroutines at once, and many types in a row.
// One line a unit. WU=<n> runs unit n alone, as the first type the process makes, and prints "<n> alive".
package main

import (
	"fmt"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"

	"ps2/other"
	"ps2/sub"
)

type routes []string

var only, _ = strconv.Atoi(os.Getenv("WU"))
var unit int

func show(label string, f func() string) {
	unit++
	if only != 0 && only != unit {
		return
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("%03d %s: PANIC %v\n", unit, label, r)
			}
		}()
		fmt.Printf("%03d %s: %s\n", unit, label, f())
	}()
}

func str(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Func:
		return "func nil=" + strconv.FormatBool(v.IsNil())
	case reflect.Chan:
		return "chan len " + strconv.Itoa(v.Len())
	case reflect.Pointer:
		if v.IsNil() {
			return "nil"
		}
		return "&" + str(v.Elem())
	case reflect.Struct:
		s := "{"
		for i := 0; i < v.NumField(); i++ {
			s += v.Type().Field(i).Name + ":" + str(v.Field(i)) + " "
		}
		return strings.TrimSpace(s) + "}"
	case reflect.Slice, reflect.Array:
		s := "["
		for i := 0; i < v.Len(); i++ {
			s += str(v.Index(i)) + " "
		}
		return strings.TrimSpace(s) + "]"
	case reflect.Map:
		var parts []string
		for _, k := range v.MapKeys() {
			parts = append(parts, str(k)+":"+str(v.MapIndex(k)))
		}
		sort.Strings(parts)
		return "map[" + strings.Join(parts, " ") + "]"
	case reflect.Interface:
		if v.IsNil() {
			return "nil"
		}
		return str(v.Elem())
	}
	return fmt.Sprint(v.Interface())
}

// made: struct { A int; F t; Z string } by StructOf, F set to x where x is given, read back, and made again.
func made(t reflect.Type, x reflect.Value) string {
	fs := []reflect.StructField{{Name: "A", Type: reflect.TypeOf(0)}, {Name: "F", Type: t}, {Name: "Z", Type: reflect.TypeOf("")}}
	st := reflect.StructOf(fs)
	v := reflect.New(st).Elem()
	v.Field(0).SetInt(41)
	if x.IsValid() {
		v.Field(1).Set(x)
	}
	v.Field(2).SetString("z")
	got := v.Field(1).Interface()
	sl := reflect.Append(reflect.MakeSlice(reflect.SliceOf(st), 0, 1), v)
	return fmt.Sprintf("%v | %s | %T | field type %v, again %v, in a slice %v", st, str(v), got, st.Field(1).Type == t, reflect.StructOf(fs) == st, str(sl.Index(0)) == str(v))
}

func of(x any) string { return made(reflect.TypeOf(x), reflect.ValueOf(x)) }

// embedded: struct { T } by StructOf, its methods by name, each called.
func embedded(x any, calls ...string) string {
	t := reflect.TypeOf(x)
	name := t.Name()
	if t.Kind() == reflect.Pointer {
		name = t.Elem().Name()
	}
	st := reflect.StructOf([]reflect.StructField{{Name: name, Type: t, Anonymous: true}})
	v := reflect.New(st).Elem()
	v.Field(0).Set(reflect.ValueOf(x))
	s := st.String()
	for _, c := range calls {
		m := v.MethodByName(c)
		if !m.IsValid() {
			s += " | " + c + " missing"
			continue
		}
		args := make([]reflect.Value, m.Type().NumIn())
		for i := range args {
			in := m.Type().In(i)
			switch in.Kind() {
			case reflect.Slice:
				args[i] = reflect.MakeSlice(in, 2, 2)
			case reflect.Int:
				args[i] = reflect.ValueOf(5).Convert(in)
			default:
				args[i] = reflect.Zero(in)
			}
		}
		out := m.Call(args)
		s += fmt.Sprintf(" | %s %v = %s", c, m.Type(), str(out[0]))
	}
	return s
}

func fn(in []reflect.Type, out []reflect.Type, ret func(args []reflect.Value) []reflect.Value, args ...reflect.Value) string {
	ft := reflect.FuncOf(in, out, false)
	f := reflect.MakeFunc(ft, ret)
	res := f.Call(args)
	s := ft.String() + " |"
	for _, r := range res {
		s += " " + str(r)
	}
	return s + fmt.Sprintf(" | again %v", reflect.FuncOf(in, out, false) == ft)
}

func main() {
	list, secret, ibox := reflect.TypeOf(sub.List()), reflect.TypeOf(other.Secret()), reflect.TypeOf(sub.IntBox())
	show("field: a slice of a named slice of sub", func() string { return of(sub.ListOfLists()) })
	show("field: a map to a named slice of sub", func() string { return of(sub.MapOfList()) })
	show("field: a pointer to a named slice of sub", func() string { return of(sub.PtrList()) })
	show("field: a func over a named slice and a generic struct of sub", func() string { return of(sub.FuncList()) })
	show("field: a channel of a generic struct of sub", func() string { return of(sub.ChanBox()) })
	show("field: an array of a named slice of sub", func() string { return of(sub.ArrList()) })
	show("field: an exported generic struct of a named slice of sub", func() string { return of(sub.BoxOfList()) })
	show("field: an exported generic struct of an unexported one", func() string { return of(sub.BoxOfBox()) })
	show("field: a pointer to a pointer to a generic struct of sub", func() string { return of(sub.PtrPtrBox()) })
	show("field: a map of slices of pointers to a generic struct of a named slice", func() string { return of(sub.Deep()) })
	show("field: a slice of a defined int of other", func() string { return of(other.SecretSlice()) })
	show("field: a map keyed by a defined int of other", func() string { return of(other.SecretMap()) })
	show("field: a pointer to a defined int of other", func() string { return of(other.SecretPtr()) })
	show("field: a func over a defined int of other", func() string { return of(other.SecretFunc()) })
	show("field: a map reflect makes from other's int to slices of sub's named slice", func() string {
		t := reflect.MapOf(secret, reflect.SliceOf(list))
		m := reflect.MakeMap(t)
		m.SetMapIndex(reflect.ValueOf(other.Secret()), reflect.Append(reflect.MakeSlice(reflect.SliceOf(list), 0, 1), reflect.ValueOf(sub.List())))
		return made(t, m)
	})
	show("field: a pointer reflect makes to other's int", func() string {
		p := reflect.New(secret)
		p.Elem().Set(reflect.ValueOf(other.Secret()))
		return made(reflect.PointerTo(secret), p)
	})
	show("field: a channel reflect makes of sub's named slice", func() string {
		c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, list), 2)
		c.Send(reflect.ValueOf(sub.List()))
		return made(c.Type(), c)
	})
	show("field: an array reflect makes of sub's generic struct", func() string { return made(reflect.ArrayOf(3, ibox), reflect.Value{}) })
	show("func: other's int and sub's named slice in, sub's generic struct out", func() string {
		return fn([]reflect.Type{secret, list}, []reflect.Type{ibox}, func(a []reflect.Value) []reflect.Value {
			b := reflect.New(ibox).Elem()
			b.Field(0).SetInt(a[0].Int() + int64(a[1].Len()))
			return []reflect.Value{b}
		}, reflect.ValueOf(other.Secret()), reflect.ValueOf(sub.List()))
	})
	show("func: a slice of other's int in, a map to sub's named slice out", func() string {
		mt := reflect.MapOf(reflect.TypeOf(""), list)
		return fn([]reflect.Type{reflect.SliceOf(secret)}, []reflect.Type{mt, secret}, func(a []reflect.Value) []reflect.Value {
			m := reflect.MakeMap(mt)
			m.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(sub.List()))
			return []reflect.Value{m, a[0].Index(1)}
		}, reflect.ValueOf(other.SecretSlice()))
	})
	show("field: a struct StructOf made with a field of sub's named slice, inside another", func() string {
		inner := reflect.StructOf([]reflect.StructField{{Name: "L", Type: list}, {Name: "S", Type: secret}})
		v := reflect.New(inner).Elem()
		v.Field(0).Set(reflect.ValueOf(sub.List()))
		v.Field(1).Set(reflect.ValueOf(other.Secret()))
		return made(inner, v) + " | " + made(reflect.SliceOf(inner), reflect.Value{})
	})
	show("embedded: sub's exported struct, methods over its unexported types", func() string {
		return embedded(sub.Wide{N: 3}, "Get", "List", "Count", "Boxed")
	})
	show("embedded: a pointer to the same", func() string { return embedded(&sub.Wide{N: 4}, "Get", "List", "Count", "Boxed") })
	show("embedded: other's exported struct, methods over its defined int", func() string {
		return embedded(other.Carrier{X: 2}, "Sec", "Add")
	})
	show("one after another: exported only, then main's, sub's, other's, a func of both, and the first again", func() string {
		var s []string
		s = append(s, of(struct{ X int }{1}))
		s = append(s, of([]routes{{"r"}}))
		s = append(s, of(sub.ListOfLists()))
		s = append(s, of(other.SecretSlice()))
		s = append(s, fn([]reflect.Type{secret, list}, []reflect.Type{routesT}, func(a []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(routes{"x"})}
		}, reflect.ValueOf(other.Secret()), reflect.ValueOf(sub.List())))
		s = append(s, of(struct{ X int }{1}))
		return strings.Join(s, " || ")
	})
	show("a func first, with other's int, then a struct with sub's, then the embedded methods", func() string {
		a := fn([]reflect.Type{secret}, []reflect.Type{secret}, func(a []reflect.Value) []reflect.Value { return a }, reflect.ValueOf(other.Secret()))
		return a + " || " + of(sub.PtrList()) + " || " + embedded(sub.Wide{N: 1}, "List", "Count") + " || " + embedded(other.Carrier{X: 1}, "Sec")
	})
	show("eight goroutines make their first types at once, three rounds", func() string {
		srcs := []any{sub.ListOfLists(), other.SecretSlice(), []routes{{"r"}}, sub.Deep(), other.SecretMap(), sub.BoxOfBox(), other.SecretFunc(), sub.ChanBox()}
		var all []string
		for round := 0; round < 3; round++ {
			res := make([]string, 8)
			var wg sync.WaitGroup
			start := make(chan bool)
			for g := 0; g < 8; g++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					defer func() {
						if r := recover(); r != nil {
							res[g] = fmt.Sprint("PANIC ", r)
						}
					}()
					<-start
					x := srcs[(g+round)%8]
					fs := []reflect.StructField{{Name: "G" + strconv.Itoa(g*10+round), Type: reflect.TypeOf(x)}, {Name: "Same", Type: list}}
					st := reflect.StructOf(fs)
					v := reflect.New(st).Elem()
					v.Field(0).Set(reflect.ValueOf(x))
					shared := reflect.StructOf([]reflect.StructField{{Name: "Shared", Type: reflect.TypeOf(srcs[round])}})
					res[g] = fmt.Sprint(str(v), " ", reflect.StructOf(fs) == st, " ", shared.NumField())
				}()
			}
			close(start)
			wg.Wait()
			all = append(all, strings.Join(res, "; "))
		}
		return strings.Join(all, " || ")
	})
	show("300 structs in a row, sub's and other's types by turns, each used", func() string {
		ok := 0
		for i := 0; i < 300; i++ {
			var x any = sub.ListOfLists()
			if i%2 == 1 {
				x = other.SecretMap()
			}
			st := reflect.StructOf([]reflect.StructField{{Name: "N" + strconv.Itoa(i), Type: reflect.TypeOf(x)}})
			v := reflect.New(st).Elem()
			v.Field(0).Set(reflect.ValueOf(x))
			if str(v.Field(0)) == str(reflect.ValueOf(x)) {
				ok++
			}
		}
		return strconv.Itoa(ok)
	})
	show("200 exported-only structs, then the embedded methods, then other's int", func() string {
		for i := 0; i < 200; i++ {
			reflect.New(reflect.StructOf([]reflect.StructField{{Name: "E" + strconv.Itoa(i), Type: reflect.TypeOf(0)}}))
		}
		return embedded(sub.Wide{N: 6}, "Get", "List", "Count", "Boxed") + " || " + embedded(other.Carrier{X: 3}, "Sec", "Add") + " || " + of(other.SecretPtr())
	})
	show("exported only, at the end", func() string { return of(map[string][]int{"k": {1}}) + " || " + of(other.Carrier{X: 1}) })
	if only != 0 {
		fmt.Printf("%03d alive\n", only)
	}
}

var routesT = reflect.TypeOf(routes(nil))
