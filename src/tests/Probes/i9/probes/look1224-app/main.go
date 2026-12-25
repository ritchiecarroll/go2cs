package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"

	yaml "go.yaml.in/yaml/v3"
)

type Shape interface{ Area() float64 }
type Named interface{ Name() string }
type Sq struct{ S float64 }
type Ci struct{ R float64 }

func (s Sq) Area() float64  { return s.S * s.S }
func (s Sq) Name() string   { return "sq" }
func (c *Ci) Area() float64 { return 3 * c.R * c.R }

type Emb struct {
	Shape
	Tag string `json:"tag" yaml:"tag"`
}
type Err struct{ Code int }

func (e *Err) Error() string { return fmt.Sprintf("err %d", e.Code) }

func try(name string, f func()) {
	defer func() {
		r := recover()
		var re runtime.Error
		if e, ok := r.(error); ok && errors.As(e, &re) {
			fmt.Printf("%s: runtime error: %v\n", name, re)
			return
		}
		fmt.Printf("%s: %v (%T)\n", name, r, r)
	}()
	f()
}

func total[T ~int | ~float64](xs ...T) (t T) {
	for _, x := range xs {
		t += x
	}
	return
}

type Conf struct {
	Name  string            `json:"name" yaml:"name"`
	Ports []int             `json:"ports" yaml:"ports"`
	Env   map[string]string `json:"env" yaml:"env"`
	Next  *Conf             `json:"next,omitempty" yaml:"next,omitempty"`
}

func main() {
	for _, s := range []Shape{Sq{2}, &Ci{1}, Emb{Sq{3}, "t"}} {
		_, named := s.(Named)
		fmt.Printf("%T %.1f named=%v\n", s, s.Area(), named)
	}
	var none Shape
	var m map[string]int
	try("nil iface", func() { none.Area() })
	try("nil embedded", func() { Emb{}.Area() })
	try("nil map", func() { m["a"] = 1 })
	try("index", func() { x := []int{1}; i := 3; fmt.Println(x[i]) })
	try("assert", func() { var a any = 1; fmt.Println(a.(string)) })
	try("assert iface", func() { var a any = &Ci{1}; fmt.Println(a.(Named)) })
	try("custom", func() { panic(&Err{7}) })
	try("repanic", func() { defer func() { panic(fmt.Sprint("again ", recover())) }(); panic("first") })
	try("divide", func() { z := 0; fmt.Println(1 / z) })

	var wg sync.WaitGroup
	var mu sync.Mutex
	out := []int{}
	ch := make(chan int, 2)
	for i := range 4 {
		wg.Add(1)
		go func() { defer wg.Done(); ch <- i * i }()
	}
	go func() { wg.Wait(); close(ch) }()
	for v := range ch {
		mu.Lock()
		out = append(out, v)
		mu.Unlock()
	}
	slices.Sort(out)
	fmt.Println(out, total(out...), total(1.5, 2))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	select {
	case <-ctx.Done():
		fmt.Println(ctx.Err(), errors.Is(ctx.Err(), context.DeadlineExceeded))
	case <-time.After(20 * time.Second):
		fmt.Println("late")
	}

	c := Conf{"a", []int{80, 443}, map[string]string{"K": "v", "A": "b"}, &Conf{Name: "b"}}
	j, err := json.Marshal(c)
	fmt.Println(string(j), err)
	y, err := yaml.Marshal(c)
	fmt.Print(string(y), err, "\n")
	var back Conf
	fmt.Println(yaml.Unmarshal(y, &back), reflect.DeepEqual(back.Ports, c.Ports), back.Next.Name)
	var anyv any
	fmt.Println(json.Unmarshal([]byte(`{"b":[1,2,{"c":null}],"a":1e3}`), &anyv), anyv)
	t := reflect.TypeOf(c)
	for i := range t.NumField() {
		fmt.Print(t.Field(i).Name, ":", t.Field(i).Type, " ")
	}
	fmt.Println()
	var b bytes.Buffer
	template.Must(template.New("t").Parse("{{range $i, $p := .Ports}}{{$i}}={{$p}};{{end}}{{.Name | printf \"%q\"}}\n")).Execute(&b, c)
	io.Copy(os.Stdout, &b)
	keys := strings.Fields("delta alpha charlie bravo")
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	fmt.Println(keys, fmt.Sprintf("%+v %#v", Sq{1}, Sq{1}), errors.Join(&Err{1}, io.EOF))
}
