package main

import "fmt"

// The direction of a value nothing stored a directional channel into comes from its static type
// where it enters the interface: a zero element, a map miss, a zero field, a receive from a closed
// channel, a zero result.

type RC <-chan int

type holder struct{ R <-chan int }

func is(v any) string {
	_, bidi := v.(chan int)
	_, recv := v.(<-chan int)
	_, send := v.(chan<- int)
	return fmt.Sprintf("%T %v %v %v", v, bidi, recv, send)
}

func variadic(cs ...<-chan int) {
	for _, c := range cs {
		fmt.Println("variadic:", is(c))
	}
}

func zeroResult() (<-chan int, error) { return nil, nil }

func values() {
	ch := make(chan int, 1)
	rc := RC(ch)
	var arr [2]<-chan int
	sl := make([]<-chan int, 2)
	m := map[string]<-chan int{}
	var st holder
	closed := make(chan (<-chan int))
	close(closed)
	fmt.Println("array element:", is(arr[1]))
	fmt.Println("slice element:", is(sl[0]))
	fmt.Println("map miss:", is(m["x"]))
	fmt.Println("field:", is(st.R))
	fmt.Println("closed receive:", is(<-closed))
	zero, _ := zeroResult()
	fmt.Println("result:", is(zero))
	list := []any{sl[0], ch, st.R}
	fmt.Println("[]any:", is(list[0]), is(list[1]), is(list[2]))

	// An inner literal with its type elided under a pointer element, and a defined source.
	fmt.Println("pointer elements:", is([]*holder{{R: ch}}[0].R), is(map[string]*holder{"a": {ch}}["a"].R))
	fmt.Println("defined source:", is([]<-chan int{rc}[0]), is(holder{R: rc}.R), is(rc))

	// Every variadic argument, not the first alone.
	variadic(ch, ch, rc, nil)
	sl = append(sl, ch, ch, rc, nil)
	for _, c := range sl {
		fmt.Println("append:", is(c))
	}

	// Narrowing changes the outermost direction and keeps the element's.
	nested := make(chan (<-chan int), 1)
	var rn <-chan (<-chan int) = nested
	fmt.Printf("nested: %T %T\n", rn, []<-chan (<-chan int){nested}[0])
	_, ofRecv := any(rn).(<-chan (<-chan int))
	_, ofBidi := any(rn).(<-chan chan int)
	fmt.Println("nested:", ofRecv, ofBidi)

	// An interface compared with a channel compares the static type's direction.
	var a any = sl[0]
	fmt.Println("==:", a == any(sl[0]), a == sl[0], sl[1] == a, a == any((chan int)(nil)))
}
