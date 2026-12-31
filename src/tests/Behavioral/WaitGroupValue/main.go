package main

import (
	"fmt"
	"reflect"
	"sync"
	"time"
)

// A sync.WaitGroup is a value: its count, its number of waiters and its semaphore are in the struct. So a copy counts for
// itself, two groups compare by what they hold, and a print shows numbers. Go's documentation forbids most of what is here
// and `go vet` reports it, but each line has one answer.

type job struct {
	name string
	wg   sync.WaitGroup
}

// word reads Go's state word: the count in the high half, the waiters in the low.
func word(wg *sync.WaitGroup) uint64 {
	return reflect.ValueOf(wg).Elem().FieldByName("state").FieldByName("v").Uint()
}

// ends says whether Wait returns soon.
func ends(wg *sync.WaitGroup) bool {
	done := make(chan bool, 1)

	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		return true
	case <-time.After(200 * time.Millisecond):
		return false
	}
}

// waiting returns once n goroutines wait on wg.
func waiting(wg *sync.WaitGroup, n uint64) {
	for i := 0; i < 10000 && word(wg)&0x7fffffff != n; i++ {
		time.Sleep(time.Millisecond)
	}
}

func caught(what string, f func()) {
	defer func() { fmt.Println(what, "->", recover()) }()
	f()
}

func main() {
	var a sync.WaitGroup
	a.Add(2)
	b := a
	b.Done()
	fmt.Println("copy:", word(&a)>>32, word(&b)>>32)
	b.Done()
	fmt.Println("copy ends:", ends(&b), "original ends:", ends(&a))
	a.Add(-2)
	fmt.Println("original ends after its own Done:", ends(&a))

	j := job{name: "j"}
	j.wg.Add(1)
	k := j
	k.wg.Done()
	fmt.Println("struct copy:", word(&j.wg)>>32, word(&k.wg)>>32, j == k)
	j.wg.Done()
	fmt.Println("struct ==:", j == k, j == job{name: "j"})

	var c, d sync.WaitGroup
	fmt.Println("unused ==:", c == d, reflect.DeepEqual(c, d))
	c.Add(1)
	fmt.Println("one used ==:", c == d, reflect.DeepEqual(c, d))
	d.Add(1)
	fmt.Println("same count ==:", c == d, reflect.DeepEqual(c, d))
	c.Done()
	d.Done()
	fmt.Println("both done ==:", c == d, c == sync.WaitGroup{})

	var p sync.WaitGroup
	fmt.Printf("%v | %+v\n", p, p)
	p.Add(3)
	fmt.Printf("%v | %+v\n", p, p)
	p.Add(-3)
	t := reflect.TypeOf(p)
	fmt.Println(t.Size(), t.NumField(), t.Field(0).Name, t.Field(1).Name, t.Field(2).Name)

	// A copy taken while a goroutine waits has the waiter in its count, and its last Done wakes nobody.
	var w sync.WaitGroup
	w.Add(1)
	woke := make(chan bool, 1)

	go func() {
		w.Wait()
		woke <- true
	}()

	waiting(&w, 1)
	x := w
	fmt.Println("waited-on copy:", word(&x)>>32, word(&x)&0x7fffffff, x == w)
	x.Done()

	select {
	case <-woke:
		fmt.Println("the copy's Done woke the original's waiter")
	case <-time.After(200 * time.Millisecond):
		fmt.Println("the original still waits")
	}

	w.Done()
	<-woke
	fmt.Println("after both:", word(&w), word(&x))

	// A slice that grows copies its elements: a pointer from before is to the old one.
	s := make([]sync.WaitGroup, 1, 1)
	s[0].Add(1)
	old := &s[0]
	s = append(s, sync.WaitGroup{})
	old.Done()
	fmt.Println("grown slice:", word(old)>>32, word(&s[0])>>32, ends(&s[0]))
	s[0].Done()

	// Many waiters, three times over one group.
	var g sync.WaitGroup
	out := make(chan int)

	for round := 0; round < 3; round++ {
		g.Add(1)

		for i := 0; i < 50; i++ {
			go func() {
				g.Wait()
				out <- 1
			}()
		}

		waiting(&g, 50)
		g.Done()
		sum := 0

		for i := 0; i < 50; i++ {
			sum += <-out
		}

		fmt.Println("round", round, sum, word(&g))
	}

	caught("below zero", func() {
		var n sync.WaitGroup
		n.Add(1)
		n.Add(-2)
	})

	var tasks sync.WaitGroup
	var mu sync.Mutex
	total := 0

	for i := range 10 {
		tasks.Go(func() {
			mu.Lock()
			total += i
			mu.Unlock()
		})
	}

	tasks.Wait()
	fmt.Println("tasks:", total, tasks == sync.WaitGroup{})
}
