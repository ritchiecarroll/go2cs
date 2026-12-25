package main

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/dig"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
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

func main() {
	c := dig.New()
	for _, f := range []any{newStop, newSig, newOut, newSvc, func(s <-chan struct{}) Done { return s }} {
		fmt.Println(c.Provide(f))
	}
	fmt.Println(c.Invoke(func(s *svc, c <-chan int, stop <-chan struct{}, d Done) {
		fmt.Println(s.log, s.Watch(c, stop), d == Done(stop))
	}))
	fmt.Println(c.Invoke(func(chan int) {}) != nil)

	app := fx.New(
		fx.WithLogger(func() fxevent.Logger { return fxevent.NopLogger }),
		fx.Provide(newStop, newSig, func() <-chan int { return make(chan int, 2) }, fx.Annotate(func() string { return "x" }, fx.ResultTags(`name:"n"`)), newSvc),
		fx.Invoke(func(lc fx.Lifecycle, s *svc, c <-chan int, stop <-chan struct{}) {
			lc.Append(fx.Hook{OnStart: func(context.Context) error { fmt.Println("start", s.Watch(c, stop)); return nil }, OnStop: func(context.Context) error { fmt.Println("stop"); return nil }})
		}),
	)
	fmt.Println(app.Err(), app.Start(context.Background()), app.Stop(context.Background()))
	fmt.Printf("%T\n", app.Done())
}
