// A write to an element of a map that is itself an element of a map: an increment, a compound assignment, a tuple
// assignment, a range clause, a for clause and a select case, each evaluating its keys once, and a plain store of every
// kind of value that Go converts.
package main

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

type counts map[string]int

type point struct{ x, y int }

type index struct {
	byName map[string]map[string]int
}

func (ix *index) add(group, name string) {
	if ix.byName[group] == nil {
		ix.byName[group] = map[string]int{}
	}
	ix.byName[group][name]++
	ix.byName[group]["total"] += 2
}

func key(s string) string {
	fmt.Print("key ", s, "; ")
	return s
}

func two() (int, error) { return 7, errors.New("seven") }

func bump[K, L comparable](m map[K]map[L]int, k K, l L) {
	m[k][l]++
	m[k][l] *= 10
}

func bumpCore[M ~map[string]int](m map[string]M) { m["x"]["core"]++ }

func bumpOuter[M ~map[string]map[string]int](m M) { m["x"]["outer"] -= 4 }

func setCore[K comparable, V any, M ~map[K]V](m map[string]M, k K, v V) {
	m["x"][k] = v
	(m["x"])[k], _ = m["x"][k], v
}

type failure struct{ code int }

func (f *failure) Error() string { return fmt.Sprint("failure ", f.code) }

type tally struct{ n int }

func (t tally) get() int { return t.n }

const limit = 7

// values stores into a map held in a map every kind of value that Go converts on the way: a constant into an interface
// takes its default type, a pointer into an interface its method set, an array and a method value's receiver are copied.
func values() {
	config := map[string]map[string]any{"server": {}}
	config["server"]["port"] = 8080
	config["server"]["ratio"] = 0.5
	config["server"]["letter"] = 'x'
	config["server"]["name"] = "n"
	config["server"]["on"] = true
	config["server"]["limit"] = limit
	config["server"]["shift"] = 1 << 3
	config["server"]["none"] = nil
	config["server"]["nil"] = (*failure)(nil)
	port, ok := config["server"]["port"].(int)
	fmt.Println(port, ok, config["server"]["port"] == any(8080), config["server"]["none"] == nil, config["server"]["nil"] == nil)
	for _, k := range []string{"port", "ratio", "letter", "name", "on", "limit", "shift", "nil"} {
		fmt.Printf("%s %T, ", k, config["server"][k])
	}
	fmt.Println()

	failures := map[string]map[int]error{"x": {}}
	failures["x"][1] = &failure{1}
	failures["x"][2] = errors.New("two")
	failures["x"][3] = nil
	var f *failure
	fmt.Println(failures["x"][1], failures["x"][2], failures["x"][3] == nil, errors.As(failures["x"][1], &f), f.code)

	n := byte(250)
	narrow := map[string]map[int]byte{"x": {}}
	narrow["x"][1] = n + 10
	narrow["x"][2] = n << 1
	narrow["x"][3] = 'c'

	array := [2]int{1, 2}
	arrays := map[string]map[int][2]int{"x": {}}
	arrays["x"][1] = array
	array[0] = 9

	t := tally{1}
	calls := []map[string]func() int{{}}
	calls[0]["get"] = t.get
	t.n = 2

	receive := map[string]map[int]<-chan int{"x": {}}
	receive["x"][1] = make(chan int, 3)
	fmt.Println(narrow, arrays, calls[0]["get"](), cap(receive["x"][1]))
	fmt.Printf("%T\n", receive["x"][1])
}

type anyKey interface{}

type named int

func (n named) Error() string { return fmt.Sprint("named ", int(n)) }

func byPointer(m map[string]map[*failure]int, f *failure) {
	m["p"][f] = f.code
	m["p"][f]++
}

// keys stores under every kind of key that Go converts, and finds each again as a single map does.
func keys() {
	nested, single := map[string]map[any]string{"a": {}}, map[any]string{}
	nested["a"][2], single[2] = "", ""
	nested["a"][2] = "int"
	single[2] = "int"
	nested["a"][limit] = "constant"
	single[limit] = "constant"
	nested["a"][limit+1] = "sum"
	single[limit+1] = "sum"
	nested["a"][1<<4] = "shift"
	single[1<<4] = "shift"
	nested["a"]['x'] = "rune"
	single['x'] = "rune"
	nested["a"]["s"] = "string"
	single["s"] = "string"
	nested["a"][int32(2)] = "int32"
	single[int32(2)] = "int32"
	for _, key := range []any{2, 7, 8, 16, 'x', "s", int32(2)} {
		fmt.Print(nested["a"][key], " ", nested["a"][key] == single[key], ", ")
	}
	fmt.Println(len(nested["a"]), len(single))

	counted := map[string]map[anyKey]int{"a": {}}
	counted["a"][2] = 1
	counted["a"][2]++
	counted["a"][2] += 5
	f := &failure{7}
	pointers := map[string]map[*failure]int{"p": {}}
	byPointer(pointers, f)
	failures := []map[error]int{{}}
	failures[0][f] = 1
	failures[0][named(3)] = 2
	fmt.Println(counted["a"][2], len(counted["a"]), pointers["p"][f], failures[0][f], failures[0][named(3)], len(failures[0]))
}

func main() {
	values()
	keys()

	m := map[string]map[string]int{"x": {"y": 1}}
	m["x"]["y"]++
	m["x"]["new"]--
	m["x"]["w"] += 5
	m["x"]["w"] <<= 2
	m["x"]["w"] &^= 4
	m[key("x")][key("z")]++
	m[key("x")][key("z")] += 2
	fmt.Println(m)

	// Tuple assignments, a swap, a comma-ok read, a range clause, a for clause and a select case.
	m["x"]["a"], m["x"]["b"] = 1, 2
	m["x"]["a"], m["x"]["b"] = m["x"]["b"], m["x"]["a"]
	var err error
	m["x"]["t"], err = two()
	fmt.Println(m, err)
	seen := map[string]map[int]bool{"s": {}}
	_, seen["s"][1] = m["x"]["a"]
	_, seen["s"][2] = m["none"]["a"]
	for m["x"]["i"] = 0; m["x"]["i"] < 3; m["x"]["i"]++ {
	}
	for i := 0; i < 2; m["x"]["p"] = i {
		i++
	}
	for m["x"]["r"], m["x"]["v"] = range []int{5, 6} {
	}
	ch := make(chan int, 1)
	ch <- 9
	select {
	case m["x"]["c"] = <-ch:
	case <-time.After(time.Minute):
	}
	fmt.Println(m, seen)

	// A defined inner map, three levels, other key and element types.
	d := map[string]counts{"x": {}}
	d["x"]["n"]++
	d["x"]["n"] += 3
	deep := map[int]map[point]map[any]string{1: {{1, 2}: {}}}
	deep[1][point{1, 2}]["s"] += "ab"
	deep[1][point{1, 2}]["t"] += "c"
	deep[1][point{1, 2}]["s"] += "d"
	small := map[string]map[byte]uint8{"x": {}}
	small["x"]['a']--
	small["x"]['b'] |= 6
	ratio := map[rune]map[bool]float64{'r': {true: 3}}
	ratio['r'][true] /= 2
	anon := map[string]map[struct{ a int }]time.Duration{"x": {}}
	anon["x"][struct{ a int }{1}] += time.Second
	fmt.Println(d, deep, small, ratio, anon)

	ix := &index{map[string]map[string]int{}}
	ix.add("g", "one")
	ix.add("g", "one")
	ix.add("h", "two")
	fmt.Println(ix.byName)

	bump(m, "x", "y")
	bumpCore(d)
	bumpOuter(m)
	setCore(d, "set", 6)
	(m["x"])["paren"] = 8
	forms := map[string]url.Values{"f": {}}
	forms["f"]["k"], err = []string{"v"}, nil
	fmt.Println(m, d, forms, err)

	defer func() { fmt.Println(recover()) }()
	m["none"]["z"]++
}
