package main

import (
	"ChannelDirectionInTypes/lib"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	clock "time"
	"unsafe"
)

// A channel with a direction whose element is a type of another package. The records of such fields and types stand in a file that has none
// of this file's imports.
type board struct {
	list    []chan<- os.Signal
	by      map[<-chan os.Signal]int
	ticks   [2]<-chan clock.Time
	files   *[]chan<- fs.FileInfo
	run     func(<-chan clock.Duration) []chan<- os.Signal
	deep    map[clock.Month][]chan<- map[string]*os.File
	twice   []<-chan (<-chan clock.Time)
	raw     []chan<- unsafe.Pointer
	unnamed []<-chan struct{ At clock.Time }
	own     []chan<- boardKey
	mail    map[string]chan<- lib.Msg
}

type boardKey struct{ N int }

type Signals []<-chan os.Signal
type Ticks map[clock.Weekday]chan<- clock.Time
type Waiter func([]<-chan os.Signal) map[string]chan<- clock.Duration
type Pairs [2]chan<- *os.File
type boards struct {
	Signals
	Ticks Ticks
	board
}

func foreign() {
	c := make(chan os.Signal, 1)
	h := board{list: []chan<- os.Signal{c}, by: map[<-chan os.Signal]int{c: 3}}

	for _, x := range []any{h, boards{}} {
		t := reflect.TypeOf(x)
		for i := range t.NumField() {
			fmt.Println(t.Field(i).Name, t.Field(i).Type)
		}
	}
	for _, x := range []any{Signals{}, Ticks{}, Pairs{}} {
		t := reflect.TypeOf(x)
		fmt.Println(t, t.Kind(), t.Elem())
	}
	w := reflect.TypeOf(Waiter(nil))
	fmt.Println(w, w.In(0), w.Out(0))
	h.list[0] <- os.Interrupt
	fmt.Println(len(c), h.by[c], <-c)
	var x any = h.list
	_, same := x.([]chan<- os.Signal)
	_, other := x.([]<-chan os.Signal)
	fmt.Println(same, other)
}
