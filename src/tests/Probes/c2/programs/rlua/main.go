package main

import (
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

func main() {
	L := lua.NewState()
	defer L.Close()
	err := L.DoString(`
local function fib(n) if n < 2 then return n end return fib(n - 1) + fib(n - 2) end
print(fib(12), fib(18), fib(20) == 6765)
local s = 0
for i = 1, 100 do s = s + i * i end
print(s, s > 1000)
local x = 1
for i = 1, 3 do x = x / 3; print(x) end
local t = {}
for i = 1, 300 do t[#t + 1] = i * 1000 end
table.sort(t, function(a, b) return a > b end)
print(#t, t[1], t[300], math.floor(t[7] / 7), string.format("%.3f", s / 7))
result = s`)
	fmt.Println(err, L.GetGlobal("result"))
}
