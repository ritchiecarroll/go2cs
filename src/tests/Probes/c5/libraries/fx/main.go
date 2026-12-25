package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/dig"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
	"go.uber.org/multierr"
	"go.uber.org/ratelimit"
)

type Config struct{ Name string }
type Logger struct{ lines []string }

func (l *Logger) Log(a ...any) { l.lines = append(l.lines, fmt.Sprint(a...)) }

type Route interface{ Pattern() string }
type echoRoute struct{}
type helloRoute struct{ l *Logger }

func (echoRoute) Pattern() string  { return "/echo" }
func (helloRoute) Pattern() string { return "/hello" }

type params struct {
	fx.In
	Cfg    *Config
	Log    *Logger
	Routes []Route    `group:"routes"`
	Opt    *time.Time `optional:"true"`
	Ro     string     `name:"ro"`
}

type results struct {
	fx.Out
	Ro string `name:"ro"`
	Rw string `name:"rw"`
}

type Server struct{ patterns []string }

func NewServer(lc fx.Lifecycle, p params) *Server {
	s := &Server{}
	for _, r := range p.Routes {
		s.patterns = append(s.patterns, r.Pattern())
	}
	lc.Append(fx.Hook{OnStart: func(context.Context) error { p.Log.Log("start ", p.Cfg.Name, p.Ro, p.Opt == nil); return nil }, OnStop: func(context.Context) error { p.Log.Log("stop"); return nil }})
	return s
}

type tb struct{}

func (tb) Logf(f string, a ...any)   {}
func (tb) Errorf(f string, a ...any) { fmt.Printf("TB "+f+"\n", a...) }
func (tb) FailNow()                  { panic("failnow") }

func main() {
	l := &Logger{}
	var srv *Server
	app := fx.New(fx.NopLogger, fx.Supply(&Config{"cfg"}), fx.Provide(func() *Logger { return l }, NewServer, func() results { return results{Ro: "ro", Rw: "rw"} }), fx.Provide(fx.Annotate(func() echoRoute { return echoRoute{} }, fx.As(new(Route)), fx.ResultTags(`group:"routes"`)), fx.Annotate(func(l *Logger) helloRoute { return helloRoute{l} }, fx.As(new(Route)), fx.ResultTags(`group:"routes"`))), fx.Decorate(func(c *Config) *Config { return &Config{c.Name + "!"} }), fx.Invoke(func(s *Server) { srv = s }), fx.Module("m", fx.Invoke(fx.Annotate(func(rw string) { l.Log(rw) }, fx.ParamTags(`name:"rw"`)))))
	fmt.Println(app.Err(), len(srv.patterns))
	fmt.Println(app.Start(context.Background()), app.Stop(context.Background()), l.lines)
	bad := fx.New(fx.NopLogger, fx.Provide(NewServer), fx.Invoke(func(*Server) {}))
	e := bad.Err().Error()
	fmt.Println(strings.Contains(e, "missing dependencies"), strings.Contains(e, "main.NewServer"), strings.Contains(e, "*main.Config"))
	fail := fx.New(fx.NopLogger, fx.Provide(func() (*Config, error) { return nil, errors.New("boom") }), fx.Invoke(func(*Config) {}))
	fmt.Println(dig.RootCause(fail.Err()))
	hook := fxtest.New(tb{}, fx.Invoke(func(lc fx.Lifecycle) {
		lc.Append(fx.StartStopHook(func() { fmt.Println("up") }, func() { fmt.Println("down") }))
	}))
	hook.RequireStart().RequireStop()
	to := fx.New(fx.NopLogger, fx.StartTimeout(20*time.Millisecond), fx.Invoke(func(lc fx.Lifecycle) {
		lc.Append(fx.Hook{OnStart: func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }})
	}))
	ctx, cancel := context.WithTimeout(context.Background(), to.StartTimeout())
	fmt.Println(to.Start(ctx))
	cancel()
	c := dig.New()
	fmt.Println(c.Provide(func(b int) string { return fmt.Sprint(b) }), c.Provide(func(s string) int { return len(s) }) != nil)
	fmt.Println(c.Provide("not a func"))
	fmt.Println(c.Invoke(func(float64) {}) != nil)
	var sb strings.Builder
	d := dig.New()
	d.Provide(func() *Config { return &Config{} })
	d.Provide(func(*Config) *Logger { return &Logger{} })
	fmt.Println(dig.Visualize(d, &sb), strings.Contains(sb.String(), `"*main.Logger" -> `))
	me := multierr.Combine(errors.New("a"), nil, multierr.Append(errors.New("b"), errors.New("c")))
	fmt.Printf("%v | %+v | %d\n", me, me, len(multierr.Errors(me)))
	rl := ratelimit.New(100, ratelimit.WithoutSlack)
	t0 := rl.Take()
	for range 9 {
		rl.Take()
	}
	fmt.Println(rl.Take().Sub(t0) >= 99*time.Millisecond)
}
