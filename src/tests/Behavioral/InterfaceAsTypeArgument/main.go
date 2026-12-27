// An interface as the type argument of a constraint that it meets by its methods and does not embed: errsink.Interface for
// proxysink.Backend[error], as httprc writes it. A C# interface implements another only where it lists it.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"InterfaceAsTypeArgument/errsink"
	"InterfaceAsTypeArgument/proxysink"
)

type TraceSink interface{ Put(context.Context, string) }

type trace struct{ lines []string }

func (t *trace) Put(_ context.Context, s string) { t.lines = append(t.lines, s) }

type count int

func (c count) Put(_ context.Context, s string) { fmt.Println("count", int(c), s) }

func setupSink[T any, S proxysink.Backend[T]](ctx context.Context, sink S, isNop func(S) bool) *proxysink.Proxy[T] {
	if isNop(sink) {
		fmt.Printf("nop %T\n", sink)
		return nil
	}
	return proxysink.New[T](sink)
}

func putAll[T any, S proxysink.Backend[T]](ctx context.Context, sink S, vs ...T) {
	for _, v := range vs {
		sink.Put(ctx, v)
	}
	fmt.Printf("%T\n", sink)
}

// The constraint is written in place and embeds the interface that is the type argument.
func readAll[R interface{ io.Reader }](r R) string {
	b, err := io.ReadAll(r)
	return fmt.Sprintf("%T %s %v", r, b, err)
}

type sized interface {
	Len() int
	io.Reader
}

func remaining[R interface{ Len() int }](r R) int { return r.Len() }

type sink[T any, S proxysink.Backend[T]] struct {
	s S
	n int
}

func (k *sink[T, S]) put(ctx context.Context, v T) { k.n++; k.s.Put(ctx, v) }

func main() {
	ctx := context.Background()

	p := setupSink[error](ctx, errsink.NewPrinter(), func(s errsink.Interface) bool { return s == nil })
	p.Put(ctx, errors.New("one"))
	p.Put(ctx, nil)
	fmt.Println(p.Run(ctx), p.Run(ctx))

	fmt.Println(setupSink[error, errsink.Interface](ctx, nil, func(s errsink.Interface) bool { return s == nil }) == nil)
	fmt.Println(setupSink[error](ctx, errsink.NewNop(), func(s errsink.Interface) bool { _, ok := s.(errsink.Nop); return ok }) == nil)

	tr := &trace{}
	q := setupSink[string, TraceSink](ctx, tr, func(s TraceSink) bool { return s == nil })
	q.Put(ctx, "a")
	fmt.Println(q.Run(ctx), tr.lines)

	putAll[string, TraceSink](ctx, tr, "b", "c")
	f := putAll[string, TraceSink]
	f(ctx, count(3), "d")
	fmt.Println(len(tr.lines))

	putAll(ctx, count(7), "concrete")
	putAll(ctx, tr, "pointer")
	r := setupSink[string](ctx, count(9), func(c count) bool { return c == 0 })
	r.Put(ctx, "e")
	fmt.Println(r.Run(ctx), tr.lines)

	var rd io.Reader = strings.NewReader("text")
	fmt.Println(readAll(rd))
	fmt.Println(readAll(strings.NewReader("pointer")))
	var sz sized = strings.NewReader("sized")
	fmt.Println(remaining(sz), readAll(sz), remaining(sz))

	k := &sink[string, TraceSink]{s: count(11)}
	k.put(ctx, "f")
	k.s = tr
	k.put(ctx, "g")
	fmt.Println(k.n, tr.lines)

	defer func() { fmt.Println("nil", recover() != nil) }()
	putAll[string, TraceSink](ctx, nil, "h")
}
