// runtime.Goexit with panics and recovers around it. Each unit runs in its own goroutine and prints the order of
// what happened. WU=<n> runs one unit. Units from 40 on end the program and run only when asked for alone.
package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type trace struct {
	mu sync.Mutex
	ev []string
}

func (t *trace) log(s string) {
	t.mu.Lock()
	t.ev = append(t.ev, s)
	t.mu.Unlock()
}

var only = -1
var count int

// unit runs body in a new goroutine and waits for the goroutine to end.
func unit(name string, body func(t *trace)) {
	count++
	if only >= 0 && only != count {
		return
	}
	if only < 0 && count >= 40 {
		return
	}
	t := &trace{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer t.log("goroutine's last defer")
		body(t)
		t.log("BODY RETURNED")
	}()
	<-done
	fmt.Printf("%03d %s: %s\n", count, name, strings.Join(t.ev, " > "))
}

func exitHere(t *trace) {
	defer t.log("exitHere defer")
	runtime.Goexit()
	t.log("AFTER GOEXIT")
}

func recoverHere(t *trace, who string) {
	// called directly by defer
	t.log(who + " recovered " + fmt.Sprint(recover()))
}

type T struct{ t *trace }

func (x T) Exit()        { exitHere(x.t) }
func (x *T) ExitPanics() { defer panic("from a method's defer"); runtime.Goexit() }

func main() {
	if s := os.Getenv("WU"); s != "" {
		only, _ = strconv.Atoi(s)
	}

	unit("Goexit alone", func(t *trace) {
		defer t.log("defer 1")
		defer t.log("defer 2")
		runtime.Goexit()
		t.log("AFTER GOEXIT")
	})
	unit("Goexit three calls down", func(t *trace) {
		defer t.log("outer defer")
		func() {
			defer t.log("middle defer")
			exitHere(t)
			t.log("MIDDLE CONTINUED")
		}()
		t.log("OUTER CONTINUED")
	})
	unit("recover during Goexit gives nil", func(t *trace) {
		defer recoverHere(t, "defer")
		runtime.Goexit()
	})
	unit("a defer panics during Goexit, the same function recovers further out", func(t *trace) {
		func() {
			defer t.log("defer after the recover")
			defer recoverHere(t, "outer defer")
			defer panic("in a defer")
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("a defer panics during Goexit, the caller recovers", func(t *trace) {
		func() {
			defer t.log("caller's later defer")
			defer recoverHere(t, "caller")
			func() {
				defer t.log("inner defer after the panic")
				defer panic("in a defer")
				runtime.Goexit()
			}()
			t.log("CALLER CONTINUED")
		}()
		t.log("CALLER'S CALLER CONTINUED")
	})
	unit("a defer panics during Goexit, recovered two frames out", func(t *trace) {
		defer t.log("outermost defer")
		func() {
			defer recoverHere(t, "two out")
			func() {
				defer t.log("one out")
				func() {
					defer panic("deep")
					runtime.Goexit()
				}()
				t.log("ONE OUT CONTINUED")
			}()
			t.log("TWO OUT CONTINUED")
		}()
		t.log("THREE OUT CONTINUED")
	})
	unit("a panic inside a deferred call, recovered inside that call", func(t *trace) {
		func() {
			defer t.log("after")
			defer func() {
				defer recoverHere(t, "inside")
				panic("inside")
			}()
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("two panics during one Goexit, each recovered further out", func(t *trace) {
		func() {
			defer t.log("last")
			defer recoverHere(t, "second recover")
			defer panic("second")
			defer t.log("between")
			defer recoverHere(t, "first recover")
			defer panic("first")
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("a panic replaces a panic during Goexit, one recover", func(t *trace) {
		func() {
			defer recoverHere(t, "recover")
			defer panic("second")
			defer panic("first")
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("control: a panic recovered, no Goexit", func(t *trace) {
		func() {
			defer recoverHere(t, "defer")
			panic("plain")
		}()
		t.log("caller continued")
	})
	unit("control: a defer's panic recovered further out, no Goexit", func(t *trace) {
		func() {
			defer recoverHere(t, "outer defer")
			defer panic("in a defer")
		}()
		t.log("caller continued")
	})
	unit("Goexit from a recover handler", func(t *trace) {
		func() {
			defer t.log("later defer")
			defer func() {
				if r := recover(); r != nil {
					t.log("recovered " + fmt.Sprint(r))
					runtime.Goexit()
				}
			}()
			panic("failed")
		}()
		t.log("CALLER CONTINUED")
	})
	unit("Goexit in a defer while a panic is not recovered yet, then recovered further out", func(t *trace) {
		func() {
			defer recoverHere(t, "outer")
			defer func() {
				t.log("defer calls Goexit")
				runtime.Goexit()
			}()
			panic("pending")
		}()
		t.log("CALLER CONTINUED")
	})
	unit("Goexit in a defer on a normal return", func(t *trace) {
		func() {
			defer t.log("later defer")
			defer runtime.Goexit()
			t.log("body done")
		}()
		t.log("CALLER CONTINUED")
	})
	unit("Goexit twice", func(t *trace) {
		func() {
			defer t.log("later defer")
			defer runtime.Goexit()
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("Goexit through a method value and an interface", func(t *trace) {
		var i interface{ Exit() } = T{t}
		f := i.Exit
		defer t.log("defer")
		f()
		t.log("CONTINUED")
	})
	unit("a pointer method's defer panics during Goexit, the caller recovers", func(t *trace) {
		func() {
			defer recoverHere(t, "caller")
			(&T{t}).ExitPanics()
			t.log("CALLER CONTINUED")
		}()
		t.log("CALLER'S CALLER CONTINUED")
	})
	unit("through reflect Call, the caller recovers the defer's panic", func(t *trace) {
		func() {
			defer recoverHere(t, "caller")
			reflect.ValueOf(func() {
				defer panic("under reflect")
				runtime.Goexit()
			}).Call(nil)
			t.log("CALLER CONTINUED")
		}()
		t.log("CALLER'S CALLER CONTINUED")
	})
	unit("through sync.Once, then the Once again", func(t *trace) {
		var once sync.Once
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer recoverHere(t, "first goroutine")
			once.Do(func() {
				defer panic("in Do")
				runtime.Goexit()
			})
			t.log("FIRST GOROUTINE CONTINUED")
		}()
		<-done
		once.Do(func() { t.log("RAN AGAIN") })
		t.log("second Do returned")
	})
	unit("through sort.Slice's less", func(t *trace) {
		func() {
			defer recoverHere(t, "caller")
			s := []int{3, 1, 2}
			sort.Slice(s, func(i, j int) bool {
				defer panic("in less")
				runtime.Goexit()
				return s[i] < s[j]
			})
			t.log("CALLER CONTINUED")
		}()
		t.log("CALLER'S CALLER CONTINUED")
	})
	unit("a mutex unlocked by a defer after the recover", func(t *trace) {
		var mu sync.Mutex
		done := make(chan struct{})
		go func() {
			defer close(done)
			mu.Lock()
			defer mu.Unlock()
			defer recoverHere(t, "holder")
			defer panic("holding")
			runtime.Goexit()
		}()
		<-done
		mu.Lock()
		t.log("locked after")
		mu.Unlock()
	})
	unit("a named result set by the recovering defer", func(t *trace) {
		f := func() (r int) {
			defer func() {
				recover()
				r = 7
			}()
			defer panic("x")
			runtime.Goexit()
			return 1
		}
		t.log("RESULT " + fmt.Sprint(f()))
	})
	unit("a channel send in a defer after the recover", func(t *trace) {
		c := make(chan string, 1)
		done := make(chan struct{})
		go func() {
			defer close(done)
			func() {
				defer func() { c <- "sent by the last defer" }()
				defer recoverHere(t, "sender")
				defer panic("p")
				runtime.Goexit()
			}()
			c <- "SENT BY THE CALLER"
		}()
		<-done
		t.log(<-c)
	})
	unit("fifty goroutines, each a defer's panic recovered further out during Goexit", func(t *trace) {
		var wg sync.WaitGroup
		var mu sync.Mutex
		continued, recovered := 0, 0
		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				func() {
					defer func() {
						if recover() != nil {
							mu.Lock()
							recovered++
							mu.Unlock()
						}
					}()
					defer panic(i)
					runtime.Goexit()
				}()
				mu.Lock()
				continued++
				mu.Unlock()
			}()
		}
		wg.Wait()
		t.log(fmt.Sprint("recovered ", recovered, ", continued ", continued))
	})
	unit("a goroutine started by a defer during Goexit", func(t *trace) {
		c := make(chan string)
		func() {
			defer func() { t.log(<-c) }()
			defer func() { go func() { c <- "child ran" }() }()
			defer recoverHere(t, "parent")
			defer panic("p")
			runtime.Goexit()
		}()
		t.log("PARENT CONTINUED")
	})
	unit("recover returns nil a second time", func(t *trace) {
		func() {
			defer recoverHere(t, "second")
			defer recoverHere(t, "first")
			defer panic("once")
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("a panic with an error value and a runtime error during Goexit", func(t *trace) {
		func() {
			defer func() {
				r := recover()
				_, isRuntime := r.(runtime.Error)
				t.log(fmt.Sprintf("recovered %v, a runtime error %v", r, isRuntime))
			}()
			defer func() {
				var m map[string]int
				m["x"] = 1
			}()
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})
	unit("a loop of defers, every third one panics, the next recovers", func(t *trace) {
		func() {
			for i := 0; i < 9; i++ {
				switch i % 3 {
				case 0:
					defer func() { t.log(fmt.Sprint("r", i, "=", recover())) }()
				case 1:
					defer panic(i)
				default:
					defer t.log(fmt.Sprint("d", i))
				}
			}
			runtime.Goexit()
		}()
		t.log("CALLER CONTINUED")
	})

	for count < 39 {
		count++
	}
	unit("FATAL: a defer's panic during Goexit, never recovered", func(t *trace) {
		defer t.log("defer")
		defer panic("never recovered")
		runtime.Goexit()
	})
	unit("FATAL: Goexit in a defer while a panic is pending, never recovered", func(t *trace) {
		defer runtime.Goexit()
		panic("pending and never recovered")
	})
	unit("FATAL: every goroutine exits, main calls Goexit", func(t *trace) {
		t.log("asking main")
	})
	if only == 42 {
		defer fmt.Println("main's defer ran")
		runtime.Goexit()
	}
	fmt.Println("alive")
}
