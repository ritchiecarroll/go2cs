package main

import (
	"fmt"

	jsoniter "github.com/json-iterator/go"
	"github.com/modern-go/reflect2"
)

type onePtr struct{ P *int }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	n := 7
	c := make(chan int, 1)
	vals := []struct {
		name string
		v    interface{}
	}{
		{"map[string]int", map[string]int{"a": 1}}, {"[1]*int", [1]*int{&n}}, {"chan int", c},
		{"func()", func() {}}, {"struct{P *int}", onePtr{&n}}, {"map[int]bool", map[int]bool{3: true}},
	}
	for _, x := range vals {
		x := x
		try("likePtr "+x.name, func() string { return fmt.Sprint(reflect2.TypeOf(x.v).LikePtr()) })
	}
	for _, i := range []int{0, 1, 4, 5} {
		x := vals[i]
		try("marshal "+x.name, func() string { b, err := jsoniter.Marshal(x.v); return fmt.Sprintf("%s err=%v", b, err) })
	}
	arr, one := [1]*int{&n}, onePtr{&n}
	try("marshal &[1]*int", func() string { b, err := jsoniter.Marshal(&arr); return fmt.Sprintf("%s err=%v", b, err) })
	try("marshal &struct{P *int}", func() string { b, err := jsoniter.Marshal(&one); return fmt.Sprintf("%s err=%v", b, err) })
	try("marshal []struct{P *int}", func() string { b, err := jsoniter.Marshal([]onePtr{one}); return fmt.Sprintf("%s err=%v", b, err) })
	fmt.Println("done")
}
