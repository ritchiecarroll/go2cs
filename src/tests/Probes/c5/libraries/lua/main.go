package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	lua "github.com/yuin/gopher-lua"
)

type Person struct{ Name string }

const script = `
local t = {}
local function p(...) local r = {} for i = 1, select('#', ...) do r[i] = tostring((select(i, ...))) end out(table.concat(r, " ")) end
p(1/3, 10/2, 7 % -3, -7 % 3, 2^10, 1e15, 1e100, 0x10, 3 == 3.0, "10" + 5, 10 .. 20)
p(string.format("%5.2f|%-5d|%05d|%x|%q|%s|%g", 3.14159, 42, 42, 255, 'a "b"\n', "z", 1e20), ("x"):rep(3), #"héllo", ("abc"):upper():byte(1, -1))
p(("hello world"):find("o w"), ("hello"):find("l+"), ("key = val"):match("^(%w+)%s*=%s*(%w+)$"), ("abc"):gsub("%w", "%0%0"), ("a,b,,c"):gsub(",", ";", 2))
for k, v in ("a=1, b=2"):gmatch("(%w+)=(%w+)") do p(k, v) end
table.sort(t); local s = {5, 2, 8, 1}; table.sort(s, function(a, b) return a > b end); p(table.concat(s, ","), #s, unpack(s, 2, 3))
table.insert(s, 1, 99); p(table.remove(s), s[1], #s, next({}))
local mt = {__index = function(t, k) return k .. "!" end, __add = function(a, b) return a.v + b.v end, __call = function(self, x) return x * 2 end, __tostring = function() return "OBJ" end, __eq = function() return true end, __lt = function(a, b) return a.v < b.v end, __len = function() return 77 end, __concat = function() return "cat" end}
local a, b = setmetatable({v = 1}, mt), setmetatable({v = 2}, mt)
p(a.foo, a + b, a(21), tostring(a), a == b, a < b, a .. "x", rawget(a, "foo"))
local co = coroutine.create(function(x) local y = coroutine.yield(x + 1); local z = coroutine.yield(y * 2); error("in co") end)
p(coroutine.resume(co, 1)); p(coroutine.resume(co, 10)); p(coroutine.resume(co)); p(coroutine.status(co), coroutine.resume(co))
p(type(select(2, pcall(function() error({code = 5}) end)))); p(pcall(error, "msg", 0)); p(pcall(function() return nil + 1 end)); p(select(2, pcall(function() local x; x.y = 1 end)))
p(xpcall(function() error("deep") end, function(e) return "handled: " .. e end))
local function fib(n) if n < 2 then return n end return fib(n - 1) + fib(n - 2) end p(fib(20))
local n = 0; for i = 10, 1, -3 do n = n + i end; repeat n = n + 1 until n > 30; while true do n = n + 1 if n > 40 then break end end p(n)
local up = {}; for i = 1, 3 do up[i] = function() i = i + 1 return i end end p(up[1](), up[1](), up[2]())
p(math.floor(-1.5), math.max(1, 5, 3), math.huge, -math.huge, math.fmod(7, 3), tonumber("ff", 16), tonumber("zz"), tostring(nil), type(p), math.pi)
goto done
p("skipped")
::done::
p(loadstring("return 1 + ")); p(loadstring("return ...")(7)); p(os.time({year=2026, month=12, day=24, hour=12}) ~= nil, os.date("!%Y-%m-%d", 0))
`

func main() {
	L := lua.NewState()
	defer L.Close()
	L.SetGlobal("out", L.NewFunction(func(L *lua.LState) int { fmt.Println(L.CheckString(1)); return 0 }))
	if err := L.DoString(script); err != nil {
		fmt.Println("ERR", err)
	}
	L.SetGlobal("double", L.NewFunction(func(L *lua.LState) int { L.Push(lua.LNumber(L.ToInt(1) * 2)); return 1 }))
	fmt.Println(L.CallByParam(lua.P{Fn: L.GetGlobal("double"), NRet: 1, Protect: true}, lua.LNumber(10)), L.Get(-1))
	L.Pop(1)
	mt := L.NewTypeMetatable("person")
	L.SetGlobal("person", mt)
	L.SetField(mt, "new", L.NewFunction(func(L *lua.LState) int {
		ud := L.NewUserData()
		ud.Value = &Person{L.CheckString(1)}
		L.SetMetatable(ud, L.GetTypeMetatable("person"))
		L.Push(ud)
		return 1
	}))
	L.SetField(mt, "__index", L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{"name": func(L *lua.LState) int {
		p := L.CheckUserData(1).Value.(*Person)
		if L.GetTop() == 2 {
			p.Name = L.CheckString(2)
			return 0
		}
		L.Push(lua.LString(p.Name))
		return 1
	}}))
	fmt.Println(L.DoString(`local p = person.new("Steve"); out(p:name()); p:name("Alice"); out(p:name()); out(5)`))
	fmt.Println(L.DoString("x = = 1"))
	fmt.Println(strings.Split(fmt.Sprint(L.DoString("local function f() person.new({}) end\nf()")), "\n")[0])
	L.DoString(`cfg = {name = "n", list = {1, 2, nested = {true}}, [10] = 1.5}`)
	t := L.GetGlobal("cfg").(*lua.LTable)
	fmt.Println(t.RawGetString("name"), t.Len(), L.GetField(t, "list").(*lua.LTable).Len(), t.RawGetInt(10))
	keys := 0
	t.ForEach(func(k, v lua.LValue) { keys++; _ = k.Type().String() + v.Type().String() })
	fmt.Println(keys)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	L.SetContext(ctx)
	err := L.DoString("while true do end")
	fmt.Println(strings.Contains(err.Error(), "context deadline exceeded"))
	co := lua.NewState(lua.Options{SkipOpenLibs: true})
	fmt.Println(co.DoString("return os") == nil, co.Get(-1), co.GetTop())
}
