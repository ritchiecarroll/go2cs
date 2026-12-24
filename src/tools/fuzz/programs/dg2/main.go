package main

import (
	"fmt"
	"os"

	"go.uber.org/dig"
)

type Done <-chan struct{}

type In struct {
	dig.In
	Stop <-chan struct{}
	Sig  chan<- os.Signal
	Name string `name:"n"`
}

type Out struct {
	dig.Out
	Name string `name:"n"`
	C    <-chan int
}

type svc struct{ log []string }

func (s *svc) Watch(c <-chan int, stop <-chan struct{}) string {
	return fmt.Sprintf("watch %T %T %d", c, stop, cap(c))
}

func newStop() <-chan struct{} { return make(chan struct{}) }
func newSig() chan<- os.Signal { return make(chan os.Signal, 1) }
func newOut() Out              { return Out{Name: "out", C: make(chan int, 4)} }
func newSvc(in In, c <-chan int) (*svc, error) {
	return &svc{[]string{in.Name, fmt.Sprintf("%T %T", in.Stop, in.Sig)}}, nil
}

func newDone(s <-chan struct{}) Done { return s }

func run(s *svc, c <-chan int, stop <-chan struct{}, d Done) {
	fmt.Println(s.log, s.Watch(c, stop), d == Done(stop))
}

func two(chan int) {}

func (s *svc) Sig(c chan<- os.Signal) { fmt.Printf("sig %T %d\n", c, cap(c)) }

func main() {
	c := dig.New()
	for _, f := range []any{newStop, newSig, newOut, newSvc, newDone} {
		fmt.Println(c.Provide(f))
	}
	fmt.Println(c.Invoke(run))
	fmt.Println(c.Invoke(two) != nil)
	fmt.Println(c.Decorate(newStop), c.Invoke(run))
}
