// Package-variable initialization guard: an initializer that runs code finds the variables after it as Go leaves them.
//
// A call in the first initializer may start a goroutine, so the converter moves that initializer out of the class's type
// initializer. What Go builds at run time in a later place has to move too, or the first initializer finds it set. What the
// linker lays out must not move: in Go every initializer finds it set. The reads go through an interface method, which Go's
// initialization order does not follow.
package main

import (
	"errors"
	"fmt"
	"regexp"
)

type codec interface{ encode(s string) string }
type plain struct{}
type async struct{}

func (plain) encode(s string) string {
	if spaces == nil {
		return s + " (no pattern yet)"
	}

	return spaces.ReplaceAllString(s, "_")
}

func (async) encode(s string) string {
	c := make(chan string)
	go func() { c <- plain{}.encode(s) }()
	return <-c
}

func title(c codec) string { return c.encode("a b c") }

var codecs = map[string]codec{"plain": plain{}, "async": async{}, "state": state{}}
var banner = title(codecs["plain"])
var early = title(codecs["state"])
var spaces = regexp.MustCompile(`\s+`)

type hook interface{ on(k string) int }
type counter struct{}

func (counter) on(k string) int {
	if seen == nil {
		seen = map[string]int{}
	}

	seen[k]++
	return len(seen)
}

func fire(h hook, k string) int { return h.on(k) }

var one = fire(counter{}, "one")
var seen = make(map[string]int)
var two = fire(counter{}, "two")

type cfg struct {
	n int
	m map[string]int
	e error
}
type num int
type table map[string]int

func (c cfg) get() int       { return c.n }
func (n num) String() string { return "num" }
func same() int              { return 1 }
func generic[T any]() int    { return 1 }

var base = 7

// The linker lays these out.
var (
	linkedNumber                    = 5
	linkedText                      = "s"
	linkedBytes                     = []byte("abc")
	linkedRunes                     = []rune("abc")
	linkedConversion                = num(3)
	linkedError                     = errors.New("e")
	linkedLiteral                   = func() int { return base }
	linkedFunc                      = same
	linkedInstance                  = generic[int]
	linkedMethodExpr                = cfg.get
	linkedPointer                   = &cfg{n: 1, e: errors.New("x")}
	linkedEmptyPointer              = &cfg{}
	linkedSlice                     = []int{1, 2}
	linkedEmptySlice                = []string{}
	linkedPointers                  = []*cfg{{n: 1}, nil}
	linkedInterface    any          = 5
	linkedNamed        fmt.Stringer = num(1)
)

// Go builds these while the program starts.
var (
	runTimeMap         = make(map[string]int)
	runTimeMapLiteral  = map[string]int{"a": 1}
	runTimeEmptyMap    = map[string]int{}
	runTimeNamedMap    = table(map[string]int{})
	runTimeChan        = make(chan int)
	runTimeSlice       = make([]int, 3)
	runTimeNew         = new(cfg)
	runTimeErrorf      = fmt.Errorf("e %d", 1)
	runTimeStruct      = cfg{m: make(map[string]int)}
	runTimeCopy        = base
	runTimeSum         = base + 1
	runTimeConversion  = num(base)
	runTimeSliced      = bothArray[:]
	runTimeMethodValue = runTimeStruct.get
	runTimeIndex       = linkedText[0]
	runTimeString      = string(linkedBytes)
)

var bothArray = [2]int{1, base}

// The address of a variable is laid out too, where the variable itself is built later.
var linkedAddress = &runTimeCopy
var linkedFieldAddress = &runTimeStruct.n

type state struct{}

func (state) encode(string) string {
	return fmt.Sprintln("linked", linkedNumber, linkedText, len(linkedBytes), len(linkedRunes), linkedConversion, linkedError != nil) +
		fmt.Sprintln("linked funcs", linkedLiteral != nil, linkedFunc != nil, linkedInstance != nil, linkedMethodExpr != nil) +
		fmt.Sprintln("linked pointers", linkedAddress != nil, linkedFieldAddress != nil, linkedPointer != nil && linkedPointer.e != nil, linkedEmptyPointer != nil) +
		fmt.Sprintln("linked slices", len(linkedSlice), linkedEmptySlice != nil, len(linkedPointers), linkedInterface != nil, linkedNamed != nil) +
		fmt.Sprintln("run time maps", runTimeMap != nil, runTimeMapLiteral != nil, runTimeEmptyMap != nil, runTimeNamedMap != nil, runTimeStruct.m != nil) +
		fmt.Sprintln("run time", runTimeChan != nil, runTimeSlice != nil, runTimeNew != nil, runTimeErrorf != nil, runTimeSliced != nil, runTimeMethodValue != nil) +
		fmt.Sprintln("run time values", runTimeCopy, runTimeSum, int(runTimeConversion), runTimeIndex, runTimeString == "")
}

func main() {
	fmt.Println(banner, "|", title(codecs["async"]))
	fmt.Println(one, two, len(seen), seen["one"])
	fmt.Print(early)
	fmt.Print(title(codecs["state"]))

	*linkedAddress, *linkedFieldAddress = 11, 12
	fmt.Println(runTimeCopy, runTimeStruct.n, runTimeMethodValue())
}
