package main

import "fmt"

// A package variable that is an array, or a struct with one in it, is zeros of its full length in Go until its initializer
// has run. Each of these gets its value after wait has started a goroutine, and an initializer above it reads or writes it
// through an interface method, a way that Go's order does not follow. It had no storage then, and the length 0.

type Doer interface{ Do() int }

type reader struct {
	name string
	read func() any
}

func (r reader) Do() (result int) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(r.name, "panic:", e)
			result = -1
		}
	}()

	fmt.Println(r.name, r.read())
	return 1
}

func run(d Doer) int { return d.Do() }

func wait(f func() int) int {
	d := make(chan int)
	go func() { d <- f() }()
	return <-d
}

type record struct {
	N int
	A [2]int
	B struct{ C [2]string }
}

type named [2]int

func (n named) Sum() int { return n[0] + n[1] }

type embeds struct {
	*inner
	A [2]int
}

type inner struct{ k int }

type words = [3]string

func two() ([2]int, map[string]int) { return [2]int{1, 2}, map[string]int{"a": 1} }

func three() ([2][2]int, record, error) { return [2][2]int{{1}}, record{N: 1}, nil }

var started = wait(func() int { return 5 })

// The content of buffer does not matter to who writes it first.
type buffers struct{}

func (buffers) Do() int { return copy(buffer[:], "ab") }

var copied = run(buffers{})
var zeros [4]byte
var buffer = zeros

type tables struct{ name string }

func (r tables) Do() int {
	return reader{r.name, func() any { return int(lower['x']) + len(lower) }}.Do()
}

var looked = run(tables{"table"})
var table [256]byte
var lower = table

type records struct{ name string }

func (r records) Do() int {
	return reader{r.name, func() any {
		return fmt.Sprint(second, second.A[1], len(second.B.C), second == record{})
	}}.Do()
}

var beforeRecord = run(records{"record"})
var first record
var second = first

type nameds struct{ name string }

func (r nameds) Do() int {
	return reader{r.name, func() any {
		return fmt.Sprint(name2.Sum(), name2, grid2, grid2[1][1], list, list[0].Sum(), plain == [2]int{}, text, len(text[2]), embed.A[1], embed.inner == nil)
	}}.Do()
}

var beforeNamed = run(nameds{"named"})
var name1 named
var name2 = name1
var grid1 [2][2]int
var grid2 = grid1
var list = [1]named{name1}
var plain = [2]int(name1)
var text1 words
var text = text1
var embed1 embeds
var embed = embed1

type pointers struct{ name string }

func (r pointers) Do() int {
	return reader{r.name, func() any {
		pointer.A[1]++
		return fmt.Sprint(pointer.A, element[1], len(element), *all[0])
	}}.Do()
}

var beforePointer = run(pointers{"pointer"})
var target1 struct{ A [2]int }
var target = target1
var pointer = &target
var element = &target.A
var all = []*struct{ A [2]int }{&target, &target1}

type tuples struct{ name string }

func (r tuples) Do() int {
	return reader{r.name, func() any {
		pair[1] += 3
		cell := &cells[1]
		cell[0]++
		return fmt.Sprint(pair, len(index), cells, rec.A, rec.B.C[1] == "")
	}}.Do()
}

var beforeTuple = run(tuples{"tuple"})
var pair, index = two()
var cells, rec, _ = three()

func main() {
	fmt.Println(started, copied, looked, beforeRecord, beforeNamed, beforePointer, beforeTuple)
	run(records{"record"})
	run(nameds{"named"})
	run(pointers{"pointer"})
	run(tuples{"tuple"})
	buffer[0], lower['x'], second.A[0], target.A[0] = 'z', 1, 2, 9
	fmt.Println(string(buffer[:1]), zeros, table['x'], first.A, *pointer, *element, *all[0])
}
