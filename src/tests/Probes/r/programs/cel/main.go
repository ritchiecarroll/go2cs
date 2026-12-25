package main

import (
	"fmt"

	"github.com/google/cel-go/cel"
)

func main() {
	env, err := cel.NewEnv(
		cel.Variable("name", cel.StringType),
		cel.Variable("age", cel.IntType),
		cel.Variable("tags", cel.ListType(cel.StringType)),
		cel.Variable("m", cel.MapType(cel.StringType, cel.DynType)),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	in := map[string]any{"name": "gopher", "age": 13, "tags": []string{"a", "bb", "ccc"}, "m": map[string]any{"x": 1.5, "y": []int{1, 2}}}
	for _, src := range []string{
		`name.startsWith("go") && age > 10`,
		`tags.filter(t, size(t) > 1).map(t, t + "!")`,
		`age % 5 == 3 ? "three" : "other"`,
		`m.x * 2.0 + double(m.y[1])`,
		`has(m.z) || "x" in m`,
		`tags.exists_one(t, t == "bb")`,
		`{"k": [1, 2u, 3.5, b"abc", null]}`,
		`name.matches("^g.*r$") && !(age in [1, 2, 3])`,
		`duration("90s") + duration("1m") == duration("150s")`,
		`1 / (age - 13)`,
		`name + 1`,
		`age >`,
		`unknown.field == 3`,
	} {
		ast, iss := env.Compile(src)
		if iss.Err() != nil {
			fmt.Println("compile:", iss.Err())
			continue
		}
		prg, err := env.Program(ast)
		if err != nil {
			fmt.Println("program:", err)
			continue
		}
		out, _, err := prg.Eval(in)
		if err != nil {
			fmt.Println("eval:", err)
			continue
		}
		s, err := cel.AstToString(ast)
		fmt.Println(s, err, "=>", ast.OutputType(), out.Type(), out.Value())
	}
}
