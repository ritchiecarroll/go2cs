package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Backend interface {
	Name() string
	Load(fn func(rd io.Reader) error) error
	Run(ctx context.Context, fn func(ctx context.Context, d time.Duration) error) error
	All() map[string]io.Reader
	Hooks() []func(io.Reader) error
	Serve(fn func(http.ResponseWriter, *http.Request) error) map[string]*http.Request
}

type Mem struct{ Text string }

func (m *Mem) Name() string                               { return "mem" }
func (m *Mem) Load(fn func(rd io.Reader) error) error     { return fn(strings.NewReader(m.Text)) }
func (m *Mem) Hooks() []func(io.Reader) error             { return []func(io.Reader) error{func(io.Reader) error { return nil }} }
func (m *Mem) All() map[string]io.Reader                  { return map[string]io.Reader{"a": strings.NewReader(m.Text)} }
func (m *Mem) Serve(fn func(http.ResponseWriter, *http.Request) error) map[string]*http.Request {
	return map[string]*http.Request{}
}
func (m *Mem) Run(ctx context.Context, fn func(ctx context.Context, d time.Duration) error) error {
	return fn(ctx, 3*time.Second)
}

type factory[T Backend] struct{ create func() (T, error) }

func (f *factory[T]) Create() (Backend, error) { return f.create() }

type Service[R Backend] struct {
	repo R
	last time.Time
}

func NewService[R Backend](r R) *Service[R] { return &Service[R]{repo: r} }

func (s *Service[R]) WithTx(ctx context.Context) error {
	return s.repo.Run(ctx, func(ctx context.Context, d time.Duration) error {
		fmt.Println("tx", d, s.repo.Name(), len(s.repo.All()), len(s.repo.Hooks()))
		return s.repo.Load(func(rd io.Reader) error { b, err := io.ReadAll(rd); fmt.Println(string(b)); return err })
	})
}

type Tx interface {
	Begin(ctx context.Context) (context.Context, func(error) error, error)
	Each(fn func(k string, t time.Time) bool)
}

type tx struct{}

func (tx) Begin(ctx context.Context) (context.Context, func(error) error, error) {
	return ctx, func(err error) error { return err }, nil
}
func (tx) Each(fn func(k string, t time.Time) bool) { fn("k", time.Unix(5, 0).UTC()) }

type Unit[A Tx, B Backend] struct {
	a A
	b B
}

func (u Unit[A, B]) Do() {
	_, end, _ := u.a.Begin(context.Background())
	u.a.Each(func(k string, t time.Time) bool { fmt.Println(k, t); return true })
	fmt.Println(end(nil), u.b.Name())
}

func main() {
	f := &factory[*Mem]{create: func() (*Mem, error) { return &Mem{"hello"}, nil }}
	b, err := f.Create()
	fmt.Println(b.Name(), err)
	fmt.Println(NewService(&Mem{"x"}).WithTx(context.Background()))
	Unit[tx, *Mem]{b: &Mem{}}.Do()
}
