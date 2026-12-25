package main

import "fmt"

var log string

func call(s string) string             { log += s + " "; return s }
func two(s string) (string, string)    { log += s + " "; return s, s }
func join(a, b string) string          { log += "join "; return a + b }
func three(a, b, c string) string      { log += "three "; return a + b + c }
func check(name string, values ...any) { fmt.Println(name, log); log = "" }

func main() {
	v1 := []any{append([]string{}, call("a"), join(two("b")))}
	check("append, ", v1)
	v2 := []any{append([]string{}, call("a"), join(two("b"))), join(two("y"))}
	check("append, a spread", v2)
	v3 := []any{append([]string{}, call("a"), join(two("b"))), call("x"), join(two("y"))}
	check("append, a call and a spread", v3)
	v4 := []any{append([]string{}, call("a"), join(two("b"))), join(two("y")), call("x")}
	check("append, a spread and a call", v4)
	v5 := []any{join(two("y")), append([]string{}, call("a"), join(two("b")))}
	check("append, spread before", v5)
	v6 := []any{min(call("a"), join(two("b")))}
	check("min, ", v6)
	v7 := []any{min(call("a"), join(two("b"))), join(two("y"))}
	check("min, a spread", v7)
	v8 := []any{min(call("a"), join(two("b"))), call("x"), join(two("y"))}
	check("min, a call and a spread", v8)
	v9 := []any{min(call("a"), join(two("b"))), join(two("y")), call("x")}
	check("min, a spread and a call", v9)
	v10 := []any{join(two("y")), min(call("a"), join(two("b")))}
	check("min, spread before", v10)
	v11 := []any{len(call("a") + join(two("b")))}
	check("len, ", v11)
	v12 := []any{len(call("a") + join(two("b"))), join(two("y"))}
	check("len, a spread", v12)
	v13 := []any{len(call("a") + join(two("b"))), call("x"), join(two("y"))}
	check("len, a call and a spread", v13)
	v14 := []any{len(call("a") + join(two("b"))), join(two("y")), call("x")}
	check("len, a spread and a call", v14)
	v15 := []any{join(two("y")), len(call("a") + join(two("b")))}
	check("len, spread before", v15)
	v16 := []any{[]byte(call("a") + join(two("b")))}
	check("bytes, ", v16)
	v17 := []any{[]byte(call("a") + join(two("b"))), join(two("y"))}
	check("bytes, a spread", v17)
	v18 := []any{[]byte(call("a") + join(two("b"))), call("x"), join(two("y"))}
	check("bytes, a call and a spread", v18)
	v19 := []any{[]byte(call("a") + join(two("b"))), join(two("y")), call("x")}
	check("bytes, a spread and a call", v19)
	v20 := []any{join(two("y")), []byte(call("a") + join(two("b")))}
	check("bytes, spread before", v20)
	v21 := []any{(call("a") + join(two("b")))[1:]}
	check("slice, ", v21)
	v22 := []any{(call("a") + join(two("b")))[1:], join(two("y"))}
	check("slice, a spread", v22)
	v23 := []any{(call("a") + join(two("b")))[1:], call("x"), join(two("y"))}
	check("slice, a call and a spread", v23)
	v24 := []any{(call("a") + join(two("b")))[1:], join(two("y")), call("x")}
	check("slice, a spread and a call", v24)
	v25 := []any{join(two("y")), (call("a") + join(two("b")))[1:]}
	check("slice, spread before", v25)
	v26 := []any{three("x", call("a"), join(two("b")))}
	check("call, ", v26)
	v27 := []any{three("x", call("a"), join(two("b"))), join(two("y"))}
	check("call, a spread", v27)
	v28 := []any{three("x", call("a"), join(two("b"))), call("x"), join(two("y"))}
	check("call, a call and a spread", v28)
	v29 := []any{three("x", call("a"), join(two("b"))), join(two("y")), call("x")}
	check("call, a spread and a call", v29)
	v30 := []any{join(two("y")), three("x", call("a"), join(two("b")))}
	check("call, spread before", v30)
	v31 := []any{[]string{call("a"), join(two("b"))}}
	check("literal, ", v31)
	v32 := []any{[]string{call("a"), join(two("b"))}, join(two("y"))}
	check("literal, a spread", v32)
	v33 := []any{[]string{call("a"), join(two("b"))}, call("x"), join(two("y"))}
	check("literal, a call and a spread", v33)
	v34 := []any{[]string{call("a"), join(two("b"))}, join(two("y")), call("x")}
	check("literal, a spread and a call", v34)
	v35 := []any{join(two("y")), []string{call("a"), join(two("b"))}}
	check("literal, spread before", v35)
	v36 := []any{map[string]string{"k": call("a"), "l": join(two("b"))}}
	check("map, ", v36)
	v37 := []any{map[string]string{"k": call("a"), "l": join(two("b"))}, join(two("y"))}
	check("map, a spread", v37)
	v38 := []any{map[string]string{"k": call("a"), "l": join(two("b"))}, call("x"), join(two("y"))}
	check("map, a call and a spread", v38)
	v39 := []any{map[string]string{"k": call("a"), "l": join(two("b"))}, join(two("y")), call("x")}
	check("map, a spread and a call", v39)
	v40 := []any{join(two("y")), map[string]string{"k": call("a"), "l": join(two("b"))}}
	check("map, spread before", v40)
	v41 := []any{call("a") + join(two("b"))}
	check("plus, ", v41)
	v42 := []any{call("a") + join(two("b")), join(two("y"))}
	check("plus, a spread", v42)
	v43 := []any{call("a") + join(two("b")), call("x"), join(two("y"))}
	check("plus, a call and a spread", v43)
	v44 := []any{call("a") + join(two("b")), join(two("y")), call("x")}
	check("plus, a spread and a call", v44)
	v45 := []any{join(two("y")), call("a") + join(two("b"))}
	check("plus, spread before", v45)
	v46 := []any{call("a") == join(two("b")) && call("t") == "t"}
	check("and, ", v46)
	v47 := []any{call("a") == join(two("b")) && call("t") == "t", join(two("y"))}
	check("and, a spread", v47)
	v48 := []any{call("a") == join(two("b")) && call("t") == "t", call("x"), join(two("y"))}
	check("and, a call and a spread", v48)
	v49 := []any{call("a") == join(two("b")) && call("t") == "t", join(two("y")), call("x")}
	check("and, a spread and a call", v49)
	v50 := []any{join(two("y")), call("a") == join(two("b")) && call("t") == "t"}
	check("and, spread before", v50)
	v51 := []any{any(call("a") + join(two("b"))).(string)}
	check("assert, ", v51)
	v52 := []any{any(call("a") + join(two("b"))).(string), join(two("y"))}
	check("assert, a spread", v52)
	v53 := []any{any(call("a") + join(two("b"))).(string), call("x"), join(two("y"))}
	check("assert, a call and a spread", v53)
	v54 := []any{any(call("a") + join(two("b"))).(string), join(two("y")), call("x")}
	check("assert, a spread and a call", v54)
	v55 := []any{join(two("y")), any(call("a") + join(two("b"))).(string)}
	check("assert, spread before", v55)
	v56 := []any{append([]string{call("a")}, join(two("b")))}
	check("append first, ", v56)
	v57 := []any{append([]string{call("a")}, join(two("b"))), join(two("y"))}
	check("append first, a spread", v57)
	v58 := []any{append([]string{call("a")}, join(two("b"))), call("x"), join(two("y"))}
	check("append first, a call and a spread", v58)
	v59 := []any{append([]string{call("a")}, join(two("b"))), join(two("y")), call("x")}
	check("append first, a spread and a call", v59)
	v60 := []any{join(two("y")), append([]string{call("a")}, join(two("b")))}
	check("append first, spread before", v60)
	v61 := []any{append([]string{}, join(two("b")))}
	check("append no call, ", v61)
	v62 := []any{append([]string{}, join(two("b"))), join(two("y"))}
	check("append no call, a spread", v62)
	v63 := []any{append([]string{}, join(two("b"))), call("x"), join(two("y"))}
	check("append no call, a call and a spread", v63)
	v64 := []any{append([]string{}, join(two("b"))), join(two("y")), call("x")}
	check("append no call, a spread and a call", v64)
	v65 := []any{join(two("y")), append([]string{}, join(two("b")))}
	check("append no call, spread before", v65)
	v66 := []any{append([]string{}, call("a"), join(two("b")), join(two("c")))}
	check("append two spreads, ", v66)
	v67 := []any{append([]string{}, call("a"), join(two("b")), join(two("c"))), join(two("y"))}
	check("append two spreads, a spread", v67)
	v68 := []any{append([]string{}, call("a"), join(two("b")), join(two("c"))), call("x"), join(two("y"))}
	check("append two spreads, a call and a spread", v68)
	v69 := []any{append([]string{}, call("a"), join(two("b")), join(two("c"))), join(two("y")), call("x")}
	check("append two spreads, a spread and a call", v69)
	v70 := []any{join(two("y")), append([]string{}, call("a"), join(two("b")), join(two("c")))}
	check("append two spreads, spread before", v70)
	v71 := three(fmt.Sprint(append([]string{}, call("a"), join(two("b")))), "x", join(two("y")))
	check("argument append", v71)
	fmt.Println(append([]string{}, call("a"), join(two("b"))), join(two("y")))
	check("Println append")
	x71, y71 := append([]string{}, call("a"), join(two("b"))), join(two("y"))
	check("assign append", x71, y71)
	v72 := three(fmt.Sprint(min(call("a"), join(two("b")))), "x", join(two("y")))
	check("argument min", v72)
	fmt.Println(min(call("a"), join(two("b"))), join(two("y")))
	check("Println min")
	x72, y72 := min(call("a"), join(two("b"))), join(two("y"))
	check("assign min", x72, y72)
	v73 := three(fmt.Sprint(three("x", call("a"), join(two("b")))), "x", join(two("y")))
	check("argument call", v73)
	fmt.Println(three("x", call("a"), join(two("b"))), join(two("y")))
	check("Println call")
	x73, y73 := three("x", call("a"), join(two("b"))), join(two("y"))
	check("assign call", x73, y73)
}
