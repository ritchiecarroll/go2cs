package main

import (
	"fmt"
	"reflect"
)

// A channel field with a direction that nothing was stored in. Go's interface value of it holds the field's type, so two of
// them are equal however the structs were made: declared, by a literal, by reflect.New.
type watcher struct {
	Done <-chan struct{}
	Name string
}
type sender struct{ Out chan<- int }
type closer <-chan struct{}
type ofNamed struct{ C closer }
type nested struct {
	In  chan (<-chan int)
	Out <-chan (chan<- string)
}
type hidden struct{ done <-chan struct{} }
type group struct {
	One   watcher
	All   []watcher
	By    map[string]watcher
	Ptr   *watcher
	Pair  [2]<-chan int
	Any   any
	Plain chan int
}

func makeGroup() group {
	var w watcher
	return group{One: w, All: []watcher{w}, By: map[string]watcher{"a": w}, Ptr: &w, Any: w}
}

func equalChannels() {
	var w watcher
	var s sender
	var n nested
	var h hidden
	var o ofNamed
	made := reflect.New(reflect.TypeOf(w)).Elem()

	fmt.Println("deep, declared and literal:", reflect.DeepEqual(w, watcher{}), reflect.DeepEqual(watcher{}, w), reflect.DeepEqual(s, sender{}))
	fmt.Println("deep, made by reflect:", reflect.DeepEqual(w, made.Interface()), reflect.DeepEqual(made.Interface(), watcher{}))
	fmt.Println("deep, nested, hidden, named:", reflect.DeepEqual(n, nested{}), reflect.DeepEqual(h, hidden{}), reflect.DeepEqual(o, ofNamed{}))
	literal := group{All: []watcher{{}}, By: map[string]watcher{"a": {}}, Ptr: &watcher{}, Any: watcher{}}
	fmt.Println("deep, a group:", reflect.DeepEqual(makeGroup(), literal), reflect.DeepEqual(&literal, &literal))

	c, d := make(chan struct{}), make(chan struct{})
	fmt.Println("deep, set:", reflect.DeepEqual(watcher{Done: c}, watcher{Done: c}), reflect.DeepEqual(watcher{Done: c}, watcher{Done: d}),
		reflect.DeepEqual(watcher{Done: c}, w))
	fmt.Println("deep, other types:", reflect.DeepEqual((<-chan int)(nil), (chan int)(nil)), reflect.DeepEqual((<-chan int)(nil), (<-chan int)(nil)))

	// The interface value of the field itself.
	for _, v := range []reflect.Value{reflect.ValueOf(w).Field(0), reflect.ValueOf(watcher{}).Field(0), made.Field(0), reflect.Zero(reflect.TypeOf(w)).Field(0)} {
		_, one := v.Interface().(<-chan struct{})
		_, two := v.Interface().(chan struct{})
		fmt.Printf("field: %T %v %v %v %v\n", v.Interface(), v.Interface() == any((<-chan struct{})(nil)), v.Interface() == any((chan struct{})(nil)), one, two)
	}
	nv := reflect.ValueOf(n)
	fmt.Printf("nested: %T %v | %T %v\n", nv.Field(0).Interface(), nv.Field(0).Interface() == any((chan (<-chan int))(nil)),
		nv.Field(1).Interface(), nv.Field(1).Interface() == any((<-chan (chan<- string))(nil)))
	named := reflect.ValueOf(o).Field(0).Interface()
	fmt.Printf("named: %T %v %v\n", named, named == any(closer(nil)), named == any((<-chan struct{})(nil)))
	set := reflect.ValueOf(watcher{Done: c}).Field(0).Interface()
	fmt.Println("set:", set == any((<-chan struct{})(c)), set == any(c))

	keys := map[any]int{(<-chan struct{})(nil): 1, (chan struct{})(nil): 2}
	keys[reflect.ValueOf(w).Field(0).Interface()] += 10
	keys[reflect.ValueOf(watcher{}).Field(0).Interface()] += 100
	fmt.Println("as a key:", len(keys), keys[(<-chan struct{})(nil)], keys[(chan struct{})(nil)])
}
