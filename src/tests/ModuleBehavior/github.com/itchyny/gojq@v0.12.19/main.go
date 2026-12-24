// The sample program for github.com/itchyny/gojq v0.12.19: queries run on a fixed value, two of them wrong on purpose, so its
// output is the same on every run and every host.
package main

import (
	"fmt"

	"github.com/itchyny/gojq"
)

func run(src string, in any) {
	q, err := gojq.Parse(src)
	if err != nil {
		fmt.Println("parse:", err)
		return
	}
	code, err := gojq.Compile(q)
	if err != nil {
		fmt.Println("compile:", err)
		return
	}
	it := code.Run(in)
	for {
		v, ok := it.Next()
		if !ok {
			break
		}
		if err, ok := v.(error); ok {
			fmt.Println("error:", err)
			break
		}
		fmt.Printf("%s => %v (%T)\n", src, v, v)
	}
}

func main() {
	in := map[string]any{"foo": []any{1, 2.5, "x"}, "b": map[string]any{"c": true}}
	run(".foo[]", in)
	run(".b.c, (.foo|length), keys", in)
	run("[.foo[]|numbers|.*2]|add", in)
	run(".foo|map(type)|join(\",\")", in)
	run("0|strftime(\"%Y-%m-%dT%H:%M:%SZ\")", nil)
	run(".foo.bar", in)
	run("[1,2", nil)
	run("reduce range(100) as $i (1; .*($i+1))", nil)
}
