package main

import (
	"fmt"
	"runtime"
)

type Handler func(string)

func (h Handler) Invoke(s string) { pc, _, _, _ := runtime.Caller(0); fmt.Println(runtime.FuncForPC(pc).Name()) }

type str string

func (s str) ToString() { pc, _, _, _ := runtime.Caller(0); fmt.Println(runtime.FuncForPC(pc).Name()) }

func main() {
	str("a").ToString()
	Handler(func(string) {}).Invoke("x")
}
