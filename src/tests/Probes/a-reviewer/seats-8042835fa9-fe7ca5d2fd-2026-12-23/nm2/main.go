// A constant KEY of an interface type, in a store into a map and into a map held in a map.
package main

import "fmt"

type K interface{}

func has(m map[any]any, k any) string {
	v, ok := m[k]
	return fmt.Sprintf("%v:%v", v, ok)
}

func main() {
	single := map[any]any{}
	single[2] = "int"
	single['r'] = "rune"
	single[1.5] = "float"
	single["s"] = "string"
	single[true] = "bool"
	fmt.Println("01 single |", has(single, 2), has(single, int32(2)), has(single, 'r'), has(single, 1.5), has(single, "s"), has(single, true), len(single))

	nested := map[string]map[any]any{"a": {}}
	nested["a"][2] = "int"
	nested["a"]['r'] = "rune"
	nested["a"][1.5] = "float"
	nested["a"]["s"] = "string"
	nested["a"][true] = "bool"
	n := nested["a"]
	fmt.Println("02 nested |", has(n, 2), has(n, int32(2)), has(n, 'r'), has(n, 1.5), has(n, "s"), has(n, true), len(n))

	const c = 3
	i := 4
	nested["a"][c] = "const"
	nested["a"][i] = "var"
	nested["a"][c+1] = "same as var"
	nested["a"][1<<3] = "shift"
	fmt.Println("03 nested, more keys |", has(n, 3), has(n, 4), has(n, 8), len(n))

	outer := map[any]map[string]int{2: {}, "k": {}}
	outer[2]["x"] = 1
	outer["k"]["y"] = 2
	fmt.Println("04 constant in the outer key |", outer[2], outer["k"], len(outer))

	named := map[string]map[K]int{"a": {}}
	named["a"][2] = 1
	named["a"][2]++
	named["a"][2] += 5
	_, ok := named["a"][2]
	fmt.Println("05 named interface key |", named["a"][2], ok, len(named["a"]))

	lit := map[string]map[any]any{"a": {2: "int", 'r': "rune"}}
	fmt.Println("06 literal |", has(lit["a"], 2), has(lit["a"], 'r'))

	delete(nested["a"], 2)
	fmt.Println("07 delete |", has(n, 2), len(n))
}
