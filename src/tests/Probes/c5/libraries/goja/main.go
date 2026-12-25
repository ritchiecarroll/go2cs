package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/dop251/goja"
)

type Obj struct {
	Field  int
	Name   string `json:"name"`
	hidden int
}

func (o *Obj) Double() int { return o.Field * 2 }

const script = `
var out = [];
function p() { out.push(Array.prototype.map.call(arguments, String).join(" ")); }
p(0.1 + 0.2, 1/3, 1e21, 1e-7, -0, 123456789012345680000, 5e-324, (25).toString(2), (0.5).toString(16), (1234.5678).toFixed(2), (1e21).toLocaleString === undefined);
p("héllo".length, "😀".length, "abc".charCodeAt(1), "a-b-c".split("-"), "x".padStart(3, "ab"), "aXbX".replace(/x/gi, (m, i) => i), "%", encodeURIComponent("é&"));
let {a, ...rest} = {a: 1, b: 2, c: [3, 4]}; p(a, JSON.stringify(rest), [...[1, 2], ...new Set([2, 2, 3])]);
class A { constructor(x) { this.x = x; } get y() { return this.x + 1; } static s() { return "s"; } #p = 5; q() { return this.#p; } }
class B extends A { constructor() { super(10); } toString() { return "B" + super.q(); } }
var b = new B(); p(b, b.y, B.s(), b instanceof A, Object.keys(b));
function* g() { var r = yield 1; try { yield r * 2; } finally { p("cleanup"); } } var it = g(); p(it.next().value, it.next(21).value, JSON.stringify(it.return(7)));
for (const [k, v] of Object.entries({q: 1, r: 2})) p(k, v);
p([3, 1, 10, 2].sort(), [3, 1, 10, 2].sort((a, b) => a - b), [1, [2, [3, [4]]]].flat(Infinity), [1, 2, 3].reduce((a, b) => a + b));
var m = new Map([["k", 1]]); m.set(NaN, 2); p(m.get(NaN), m.size, [...m.keys()]);
p(/(\d+)-(?<n>\w+)/.exec("12-ab").groups.n, "2026-12-24".match(/\d+/g), /^(?:a|ab)(c|bcd)$/.test("abcd"), "aBc".replace(/b/i, "[$&]"));
p(typeof null, typeof undefined, void 0 == null, [] + {}, [] == false, "b" > "a", 5 % -3, -5 % 3, 2 ** 10, 7 >>> 1, -1 >>> 28, ~5, 1 << 31);
p(new Date(Date.UTC(2026, 11, 24, 13)).toISOString(), Date.UTC(2020, 1, 30), JSON.stringify({d: new Date(0), u: undefined, n: null, a: [undefined], s: "\u2028\"\n"}));
p(Symbol("s").toString(), parseInt("0x1f"), parseFloat("3.14abc"), Number(""), Number(" 12 "), isNaN("x"), Math.max(), Math.round(-0.5), Math.hypot(3, 4), Math.trunc(-4.7));
label: for (var i = 0; i < 3; i++) { for (var j = 0; j < 3; j++) { if (j == 1) continue label; if (i == 2) break label; p("l", i, j); } }
try { null.x } catch (e) { p(e, e instanceof TypeError); } try { undefinedVar } catch (e) { p(e.message); }
var px = new Proxy({}, {get: (t, k) => "got " + String(k)}); p(px.foo, Reflect.has({z: 1}, "z"));
p(10n ** 20n, 7n / 2n, typeof 1n, BigInt("0xff"), new Uint8Array([1, 256, -1]), new Float64Array([1.5]).buffer.byteLength);
var t = (s, ...v) => s.raw.join("|") + v; p(t` + "`a${1}\\n${2}c`" + `, ` + "`x${1+1}y`" + `);
(function f(n) { return n < 2 ? n : f(n - 1) + f(n - 2); })(18);
`

func main() {
	vm := goja.New()
	_, err := vm.RunString(script)
	if err != nil {
		fmt.Println("script:", err)
	}
	var out []string
	fmt.Println(vm.ExportTo(vm.Get("out"), &out))
	for _, l := range out {
		fmt.Println(l)
	}
	v, err := vm.RunString("2 + 2")
	fmt.Println(v.Export().(int64), err)
	vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))
	vm.Set("o", &Obj{Field: 21, Name: "n"})
	vm.Set("add", func(a, b int) (int, error) {
		if a < 0 {
			return 0, errors.New("negative")
		}
		return a + b, nil
	})
	vm.Set("raw", func(c goja.FunctionCall) goja.Value { return vm.ToValue(len(c.Arguments)) })
	v, err = vm.RunString(`o.Field++; [o.Field, o.double(), o.name, add(1, "2"), raw(1,2,3), Object.keys(o).join()].join("|")`)
	fmt.Println(v, err)
	_, err = vm.RunString("add(-1, 0)")
	fmt.Println(err)
	_, err = vm.RunString("function thrower() {\n  throw new RangeError('oops');\n}\nthrower()")
	var ex *goja.Exception
	if errors.As(err, &ex) {
		fmt.Println(ex.Value(), "|", ex.String())
	}
	_, err = vm.RunString("var x = ;")
	fmt.Println(err)
	vm.RunString("function sum(a, b) { return a + b }")
	sum, ok := goja.AssertFunction(vm.Get("sum"))
	r, err := sum(goja.Undefined(), vm.ToValue(40), vm.ToValue("2"))
	fmt.Println(ok, r, err)
	var fn func(int, int) (int, error)
	vm.ExportTo(vm.Get("sum"), &fn)
	fmt.Println(fn(40, 2))
	var s struct {
		A int
		B []string
		C map[string]any
	}
	v, _ = vm.RunString(`({A: 1, B: ["x", 2], C: {k: [1, 2.5, true, null]}})`)
	fmt.Println(vm.ExportTo(v, &s), s, v.Export())
	time.AfterFunc(100*time.Millisecond, func() { vm.Interrupt("halt") })
	_, err = vm.RunString("for (;;) {}")
	var ie *goja.InterruptedError
	fmt.Println(errors.As(err, &ie), ie.Value())
	vm.ClearInterrupt()
	pr, err := goja.Compile("test.js", "a * 2", true)
	vm.Set("a", 8)
	v, _ = vm.RunProgram(pr)
	fmt.Println(v, err)
	vm.RunString(`var res = []; Promise.resolve(1).then(v => { res.push(v); throw 2 }).catch(e => res.push(e)).finally(() => res.push("f")); (async () => { res.push(await 5) })(); res.push("sync")`)
	fmt.Println(vm.Get("res"))
}
