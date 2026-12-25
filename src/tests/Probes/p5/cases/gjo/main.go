package main

import (
	"fmt"

	"github.com/dop251/goja"
)

func main() {
	vm := goja.New()
	vm.Set("add", func(a, b int) int { return a + b })
	for _, src := range []string{
		`class A { #x=1; get x(){return this.#x} static s = 5 }; [new A().x, A.s, add(2,3)].join()`,
		`let m = new Map([[1,'a'],[2,'b']]); JSON.stringify([...m].map(([k,v])=>({k,v})))`,
		`(function*(){ yield 1; yield* [2,3] })().next().value + [...'añb'].length`,
		`'2024-01-02'.replace(/(\d+)-(\d+)/g, (_, a, b) => b + '/' + a)`,
		`(0.1+0.2).toFixed(20) + ' ' + 1e21 + ' ' + (255).toString(16) + ' ' + parseFloat('3.14abc') + ' ' + (1/3)`,
		`try { null.x } catch (e) { e.name + ': ' + e.message }`,
		`let s = 0; for (const x of [3,1,2].sort()) s = s*10 + x; s`,
		`Object.entries({a:1,b:[1,{c:2}]}).flat().length + typeof Symbol.iterator`,
		`new Date(0).toISOString() + ' ' + (10n**20n)`,
		`undefinedVar + 1`,
		`const {a, ...r} = {a:1,b:2,c:3}; JSON.stringify([a, r, null ?? 4, [1,2,3].at(-1)])`,
		`new Uint8Array([1,300,-1]).map(x => x*2).toString() + 'x'.padStart(4,'ab')`,
	} {
		v, err := vm.RunString("(()=>{ return eval(" + fmt.Sprintf("%q", src) + ") })()")
		fmt.Println(v, err)
	}
}
