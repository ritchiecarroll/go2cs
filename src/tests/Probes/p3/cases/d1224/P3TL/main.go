package main

import (
	"fmt"
	"io"
	"strings"
)

type mover interface{ M(any) }

type impl struct{}

func (impl) M(v any) {}

func main() {
	var r interface{ io.Reader } = strings.NewReader("abc")
	var v any = []interface{ io.Reader }{r}
	_, ok1 := v.([]interface {
		Read(p []byte) (n int, err error)
	})
	_, ok2 := v.([]interface{ io.Reader })
	var w interface {
		Read(p []byte) (n int, err error)
	} = strings.NewReader("x")
	var u any = []interface{ Read([]uint8) (int, error) }{w}
	_, ok3 := u.([]interface {
		Read(p []byte) (n int, err error)
	})
	_, ok4 := u.([]interface{ io.Reader })
	fmt.Println(1, ok1, ok2, ok3, ok4)
	var m interface{ mover } = impl{}
	var n interface{ M(interface{}) } = impl{}
	var x any = []interface{ mover }{m}
	_, ok5 := x.([]interface{ M(any) })
	var y any = []interface{ M(interface{}) }{n}
	_, ok6 := y.([]interface{ mover })
	_, ok7 := y.([]interface{ M(any) })
	fmt.Println(2, ok5, ok6, ok7)
	var a any = map[string]interface{ mover }{"k": m}
	_, ok8 := a.(map[string]interface{ M(interface{}) })
	var b any = func(interface{ M(any) }) {}
	_, ok9 := b.(func(interface{ mover }))
	fmt.Println(3, ok8, ok9)
}
