package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

type Config struct{ Name string }

type Clock interface{ Now() string }
type fixed struct{}

func (fixed) Now() string { return "noon" }

type Handler struct {
	fx.Out
	F func(string) string `group:"handlers"`
}

type Server struct {
	cfg  Config
	hs   []func(string) string
	done chan struct{}
}

type Params struct {
	fx.In
	Cfg   Config
	Clock Clock
	Hs    []func(string) string `group:"handlers"`
	Tag   string                `name:"tag"`
	Extra *int                  `optional:"true"`
}

func NewServer(lc fx.Lifecycle, p Params, sd fx.Shutdowner) (*Server, error) {
	if p.Cfg.Name == "" {
		return nil, errors.New("no name")
	}
	s := &Server{cfg: p.Cfg, hs: p.Hs, done: make(chan struct{})}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			_, dl := ctx.Deadline()
			fmt.Println("start", s.cfg.Name, p.Clock.Now(), len(s.hs), p.Tag, p.Extra == nil, dl)
			go func() { <-s.done }()
			return nil
		},
		OnStop: func(context.Context) error {
			close(s.done)
			fmt.Println("stop", s.cfg.Name)
			return nil
		},
	})
	lc.Append(fx.StartStopHook(func() { fmt.Println("second start") }, func() error { fmt.Println("second stop"); return nil }))
	return s, nil
}

type events struct{ n int }

func (e *events) LogEvent(ev fxevent.Event) {
	e.n++
	switch ev := ev.(type) {
	case *fxevent.Started:
		fmt.Println("event started", ev.Err)
	case *fxevent.Stopping:
		fmt.Println("event stopping", ev.Signal)
	case *fxevent.Stopped:
		fmt.Println("event stopped", ev.Err)
	case *fxevent.Provided:
		fmt.Println("event provided", ev.OutputTypeNames, ev.ModuleName, ev.Err)
	case *fxevent.Invoked:
		fmt.Println("event invoked", ev.Err != nil)
	}
}

func options(name string) fx.Option {
	return fx.Options(
		fx.Supply(Config{name}),
		fx.Provide(
			NewServer,
			fx.Annotate(func() fixed { return fixed{} }, fx.As(new(Clock))),
			func() Handler { return Handler{F: func(s string) string { return "a" + s }} },
			fx.Annotate(func(c Config) func(string) string { return func(s string) string { return c.Name + s } }, fx.ResultTags(`group:"handlers"`)),
			fx.Annotate(func() string { return "tagged" }, fx.ResultTags(`name:"tag"`)),
		),
		fx.WithLogger(func() fxevent.Logger { return &events{} }),
	)
}

func main() {
	app := fx.New(options("srv"), fx.Module("mod", fx.Provide(func(c Config) int { return len(c.Name) }), fx.Decorate(func(c Config) Config { c.Name += "!"; return c }), fx.Invoke(func(c Config, n int) { fmt.Println("module", c.Name, n) })),
		fx.Invoke(func(s *Server, lc fx.Lifecycle) {
			lc.Append(fx.Hook{OnStart: func(context.Context) error {
				go func() {
					time.Sleep(50 * time.Millisecond)
					syscall.Kill(os.Getpid(), syscall.SIGTERM)
				}()
				return nil
			}})
			fmt.Println("invoke", len(s.hs))
		}))
	fmt.Println("err", app.Err())
	app.Run()

	bad := fx.New(options(""), fx.Invoke(func(*Server) {}))
	fmt.Println("bad", bad.Err() != nil)
	miss := fx.New(fx.NopLogger, fx.Invoke(func(chan<- int) {}))
	fmt.Println("missing", miss.Err() != nil)

	var srv *Server
	two := fx.New(options("two"), fx.Populate(&srv), fx.StartTimeout(time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fmt.Println(two.Start(ctx), srv.cfg.Name, len(srv.hs))
	fmt.Println(two.Stop(ctx))

	var sd fx.Shutdowner
	three := fx.New(fx.NopLogger, fx.Populate(&sd))
	fmt.Println(three.Start(ctx))
	go sd.Shutdown(fx.ExitCode(3))
	sig := <-three.Wait()
	fmt.Println("wait", sig.Signal, sig.ExitCode, three.Stop(ctx))
}
