package main

import "fmt"

type args struct{ pkg int }

func first() {
	type T struct{ A int }
	v := any(struct{ In []struct{ X T } }{[]struct{ X T }{{T{1}}}})
	fmt.Println(v.(struct{ In []struct{ X T } }).In[0].X.A)
}

func second() {
	type T struct{ B string }
	v := any(struct{ In []struct{ X T } }{[]struct{ X T }{{T{"b"}}}})
	fmt.Println(v.(struct{ In []struct{ X T } }).In[0].X.B)
}

func table1() {
	type args struct{ a, b int }
	tests := []struct {
		name string
		in   args
	}{{"one", args{1, 2}}, {"two", args{3, 4}}}
	for _, tt := range tests {
		fmt.Println(tt.name, tt.in.a+tt.in.b)
	}
}

func table2() {
	type args struct{ s string }
	tests := []struct {
		name string
		in   args
	}{{"x", args{"s"}}}
	for _, tt := range tests {
		fmt.Println(tt.name, tt.in.s)
	}
	h := any(struct {
		T []struct {
			name string
			in   args
		}
	}{tests})
	got := h.(struct {
		T []struct {
			name string
			in   args
		}
	})
	fmt.Println(len(got.T), got.T[0].in.s)
}

// The package type args, while table1 and table2 have their own.
func pkgArgs(v any) {
	switch r := v.(type) {
	case []struct {
		name string
		in   args
	}:
		fmt.Println("package args", r[0].in.pkg)
	case map[string]*struct{ in *args }:
		fmt.Println("map", r["k"].in.pkg)
	default:
		fmt.Println("no")
	}
}

func inner(v any) {
	type T struct{ A int }
	w := any([]struct{ X T }{{T{5}}})
	r, ok := w.([]struct{ X T })
	fmt.Println(ok, r[0].X.A)
	_, ok = v.([]struct{ X T })
	fmt.Println(ok)
	m := any(map[string]struct{ F func(T) *T }{"a": {}})
	_, ok = m.(map[string]struct{ F func(T) *T })
	fmt.Println(ok)
	i := any([]interface{ Get() T }{nil})
	_, ok = i.([]interface{ Get() T })
	fmt.Println(ok)
}

func inner2() any {
	type T struct{ A int }
	i := any([]interface{ Get() T }{nil})
	_, ok := i.([]interface{ Get() T })
	fmt.Println(ok)
	return []struct{ X T }{{T{5}}}
}

func main() {
	first()
	second()
	table1()
	table2()
	pkgArgs([]struct {
		name string
		in   args
	}{{"n", args{7}}})
	pkgArgs(map[string]*struct{ in *args }{"k": {&args{8}}})
	inner(inner2())
}
