package main

import (
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

func run(src string) {
	L := lua.NewState()
	defer L.Close()
	var out []string
	L.SetGlobal("emit", L.NewFunction(func(L *lua.LState) int { out = append(out, L.ToStringMeta(L.Get(1)).String()); return 0 }))
	err := L.DoString(src)
	fmt.Println(out, err)
}

func main() {
	run(`local function fib(n) if n < 2 then return n end return fib(n-1) + fib(n-2) end
for i = 0, 18 do emit(fib(i)) end`)
	run(`local function f(n) return n + 1 end emit(f(1)) emit(f(1) + f(2))`)
	run(`local function s(n) if n == 0 then return 0 end return n + s(n-1) end emit(s(1)) emit(s(5)) emit(s(100))`)
	run(`local function s(n) if n == 0 then return 0 end return s(n-1) + n end emit(s(1)) emit(s(5)) emit(s(100))`)
	run(`local function g(n) if n < 2 then return n end local a = g(n-1) local b = g(n-2) return a + b end emit(g(10)) emit(g(18))`)
	run(`function h(n) if n < 2 then return n end return h(n-1) + h(n-2) end emit(h(10)) emit(h(18))`)
}
