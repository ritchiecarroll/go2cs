package main

import (
	in "ChannelDirectionInTypes/internal/inner"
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
	boxes   []chan<- lib.Box[clock.Time]
	ints    map[<-chan lib.IntBox]chan<- *lib.Box[in.Event]
	inner   [1]chan<- in.Event
	pairs   *[]<-chan in.Pair[os.Signal, *lib.IntBox]
	events  func(...[]<-chan in.Events) (map[string]chan<- fs.FileMode, error)
}

type boardKey struct{ N int }

type Signals []<-chan os.Signal
type Ticks map[clock.Weekday]chan<- clock.Time
type Waiter func([]<-chan os.Signal) map[string]chan<- clock.Duration
type Pairs [2]chan<- *os.File
type Inner map[<-chan in.Event][]chan<- lib.Box[in.Pair[lib.IntBox, os.Signal]]
type Boxes *[]<-chan lib.IntBox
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
	for _, x := range []any{Signals{}, Ticks{}, Pairs{}, Inner{}, Boxes(nil)} {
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
	x = []chan<- in.Pair[os.Signal, lib.IntBox]{nil}
	_, same = x.([]chan<- in.Pair[os.Signal, lib.IntBox])
	_, other = x.([]<-chan in.Pair[os.Signal, lib.IntBox])
	fmt.Printf("%T %v %v\n", x, same, other)
	switch x.(type) {
	case []<-chan in.Pair[os.Signal, lib.IntBox]:
		fmt.Println("receive")
	case []chan<- in.Pair[os.Signal, lib.IntBox]:
		fmt.Println("send")
	}
}
