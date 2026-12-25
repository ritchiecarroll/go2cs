package main

import (
	"errors"
	"fmt"
	"reflect"
	"unicode/utf8"
)

type W func(string) int
type P func(string, ...any) (int, error)

func plain() func(string) int { return utf8.RuneCountInString }
func use(f func(string) int) int { return f("éé") }

type T struct{ F func(string, ...any) string }

func main() {
	var a any = utf8.RuneCountInString
	_, isW := a.(W)
	f, isF := a.(func(string) int)
	fmt.Println(isW, isF, f("é"), a != nil)
	fmt.Printf("%T %T\n", a, fmt.Sprintf)
	switch g := a.(type) {
	case W:
		fmt.Println("W")
	case func(string) int:
		fmt.Println("func", g("éé"))
	}
	fmt.Println(reflect.TypeOf(fmt.Errorf), reflect.ValueOf(fmt.Sprintf).Pointer() == reflect.ValueOf(fmt.Sprintf).Pointer())
	any1 := []any{fmt.Sprintf, utf8.RuneCountInString}
	fmt.Println(len(any1), plain()("é"), use(utf8.RuneCountInString))
	h := fmt.Printf
	h("%d\n", 5)
	defer fmt.Printf("deferred %d\n", 1)
	defer h("deferred var %d\n", 2)
	done := make(chan bool)
	go func() { defer close(done); fmt.Printf("go %d\n", 3) }()
	<-done
	m := map[string]func(string, ...any) string{"s": fmt.Sprintf}
	m["t"] = fmt.Sprintf
	t := T{fmt.Sprintf}
	t.F = m["t"]
	fmt.Println(m["s"]("%d", 1), t.F("%v", "x"))
	p := P(fmt.Printf)
	p("%s\n", "conv")
	w := reflect.ValueOf(utf8.RuneCountInString).Convert(reflect.TypeFor[W]()).Interface().(W)
	fmt.Println(w("éé"), errors.Is(nil, nil))
	x := h
	x = fmt.Printf
	x("%d\n", 6)
	fs := [...]func(string) (rune, int){utf8.DecodeRuneInString}
	fmt.Println(fs[0]("é"))
}
