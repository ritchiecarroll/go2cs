package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"
	"unsafe"

	"WitnessFuncMapTypes/geom"
	"WitnessFuncMapTypes/loc"
	"WitnessFuncMapTypes/mem"
	"WitnessFuncMapTypes/store"
)

// Repository is this package's own interface, and Service holds a pointer that has its methods.
type Repository interface {
	Name() string
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
	Steps() map[string]func(context.Context) error
}

type Service[R Repository] struct{ repo R }

func (s *Service[R]) Run(ctx context.Context) error {
	return s.repo.WithTx(ctx, func(ctx context.Context) error {
		fmt.Println("in", s.repo.Name(), len(s.repo.Steps()), ctx.Err())
		return ctx.Err()
	})
}

type memory struct{ calls int }

func (m *memory) Name() string { return fmt.Sprint("memory ", m.calls) }

func (m *memory) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	m.calls++
	return fn(ctx)
}

func (m *memory) Steps() map[string]func(context.Context) error {
	return map[string]func(context.Context) error{"one": func(ctx context.Context) error { return ctx.Err() }}
}

func show(rd io.Reader) error {
	b, err := io.ReadAll(rd)
	fmt.Printf("%q\n", b)
	return err
}

func backend() {
	f := loc.New(func() (*mem.Mem, error) { return &mem.Mem{Text: "hello"}, nil })
	fmt.Println(f.Describe())

	b, err := f.Create()
	fmt.Println(b.Name(), err)
	fmt.Println(b.Load(1, show))
	fmt.Println(b.Save(strings.NewReader("other")), b.Name())
	fmt.Println(b.LoadNamed(show))
	fmt.Println(b.List(func(info store.Info) error { return fmt.Errorf("info %d", info.N) }))

	rd, err := b.Open()()
	fmt.Println(show(rd), err)

	parts := b.Parts()
	fmt.Println(show(parts["head"]), show(parts["tail"]))
	fmt.Println(b.Hooks()[0](strings.NewReader("abc"), 4*time.Second))
	fmt.Println(b.Each(func(rds ...io.Reader) int { return len(rds) }))
	fmt.Println(b.Handlers()["save"](strings.NewReader("handled")), b.Name())
	fmt.Println(b.Visit(func(parts map[string]io.Reader, sizes map[time.Duration]int) int {
		return len(parts) + sizes[time.Second]
	}))
	fmt.Println(b.Files(func(f fs.File, rd io.Reader, mode fs.FileMode) string {
		return fmt.Sprint(f == nil, show(rd), " ", mode)
	}))
	fmt.Println(b.Stat(func(name string, info os.FileInfo) bool { return name == "handled" && info == nil }))

	fmt.Println(b.Size(nil))

	n := int32(30)
	fmt.Println(b.Peek(unsafe.Pointer(&n), func(ps ...unsafe.Pointer) map[string]unsafe.Pointer {
		return map[string]unsafe.Pointer{"last": ps[len(ps)-1]}
	}))
	fmt.Println(*b.Nest(func(next func(store.Info) []store.Info, modes map[string]fs.FileMode, all []fs.FileMode) func() store.Info {
		fmt.Println(modes["handled"], all)
		return func() store.Info { return next(store.Info{N: len(all)})[1] }
	}))

	fmt.Println(loc.New(func() (*mem.Mem, error) { return nil, errors.New("no store") }).Describe())
}

func codec() {
	r := &loc.Reader[int, *mem.Ints]{Codec: &mem.Ints{Base: 5}}
	fmt.Println(r.Names(), r.Held().All()["sum"]([]int{1, 2}, os.Stdout))
	fmt.Println(r.Held().Decode(func(e int, rd io.Reader) (int, error) {
		n := 0
		_, err := fmt.Fscan(rd, &n)
		return e + n, err
	}))
}

func surface() {
	plane := mem.Plane{Point: geom.Point{X: 2, Y: 3}}
	moving := &mem.Moving{Plane: plane}
	fmt.Println(loc.Held[mem.Plane]{Surface: plane}.Walk())
	fmt.Println(loc.Held[*mem.Moving]{Surface: moving}.Walk())
	fmt.Println(loc.Held[store.Surface]{Surface: moving}.Walk())
	fmt.Println(plane.Point, moving.Point)
}

func main() {
	backend()
	codec()
	surface()

	s := &Service[*memory]{repo: &memory{}}
	ctx, cancel := context.WithCancel(context.Background())
	fmt.Println(s.Run(ctx))
	cancel()
	fmt.Println(s.Run(ctx))
}
