package main

import (
	"fmt"

	"github.com/google/cel-go/cel"
)

func main() {
	env, err := cel.NewEnv(cel.Variable("name", cel.StringType), cel.Variable("n", cel.IntType), cel.Variable("xs", cel.ListType(cel.IntType)))
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, e := range []string{
		`name.startsWith("a") && n > 3`, `n * 2 + 1`, `xs.filter(x, x > 1).map(x, x * n)`, `"hi " + name + (n > 10 ? "!" : "?")`, `n +`, `nope == 1`,
	} {
		ast, iss := env.Compile(e)
		if iss.Err() != nil {
			fmt.Println("error:", iss.Err())
			continue
		}
		prg, err := env.Program(ast)
		if err != nil {
			fmt.Println(err)
			continue
		}
		out, _, err := prg.Eval(map[string]any{"name": "abc", "n": 5, "xs": []int64{1, 2, 3}})
		fmt.Println(ast.OutputType(), out, err)
	}
}
