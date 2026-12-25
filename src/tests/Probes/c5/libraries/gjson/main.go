package main

import (
	"fmt"

	"github.com/tidwall/gjson"
)

const json = `{"name": {"first": "Tom", "last": "Anderson"}, "age":37, "big":12345678901234567890, "f":1.50, "children": ["Sara","Alex","Jack"], "fav.movie": "Deer Hunter",
  "friends": [{"first": "Dale", "last": "Murphy", "age": 44, "nets": ["ig", "fb", "tw"]}, {"first": "Roger", "last": "Craig", "age": 68, "nets": ["fb", "tw"]}, {"first": "Jane", "last": "Murphy", "age": 47, "nets": ["ig", "tw"]}],
  "uni":"h\u00e9 \ud83d\ude00\n", "nil":null, "t":true}`

func main() {
	fmt.Println(gjson.Get(json, "name.last"))
	for _, p := range []string{"name", "age", "big", "f", "children", "children.#", "children.1", "child*.2", "c?ildren.0", `fav\.movie`, "friends.#.first", "friends.1.last", `friends.#(last=="Murphy").first`, `friends.#(last=="Murphy")#.first`, `friends.#(age>45)#.last`, `friends.#(first%"D*").last`, `friends.#(nets.#(=="fb"))#.first`, "children|@reverse", "children|@reverse|0", `{name.first,age,"n":friends.#}`, "[age,t,nil]", "@this|age", "name|@pretty", "name|@ugly", "name|@keys", "name|@values", "uni", "nil", "t", "missing", "friends|@flatten", "age|@tostr"} {
		r := gjson.Get(json, p)
		fmt.Printf("%s => %s %s exists=%v\n", p, r.Type, r, r.Exists())
	}
	r := gjson.Parse(json)
	fmt.Println(r.Get("age").Int(), r.Get("big").Uint(), r.Get("big").Int(), r.Get("f").Float(), r.Get("t").Bool(), r.Get("uni").Str, r.Get("nil").Value())
	r.Get("friends.0").ForEach(func(key, value gjson.Result) bool {
		fmt.Println(key, value.Index, value.Raw)
		return key.Str != "age"
	})
	m, ok := gjson.Parse(json).Value().(map[string]any)
	fmt.Println(len(m), ok, m["children"], m["age"])
	fmt.Println(gjson.Valid(json), gjson.Valid(json[1:]), gjson.GetMany(json, "name.first", "age", "x"))
	gjson.AddModifier("case", func(json, arg string) string { return `"` + arg + `"` })
	fmt.Println(gjson.Get(json, "children|@case:upper"))
	gjson.ForEachLine("{\"a\":1}\n{\"a\":2}\n[3]", func(line gjson.Result) bool { fmt.Println(line.Get("a"), line.IsArray()); return true })
	for _, p := range r.Get("friends.#.age").Paths(json) {
		fmt.Println(p)
	}
	fmt.Println(r.Get("name").Map()["first"], r.Get("children").Array(), r.Get("age").Less(r.Get("name.first"), true))
}
