package main

import (
	"fmt"
	"io"

	"example.com/f1/lib"
)

type reader interface {
	Read(p []byte) (int, error)
	Close() error
}
type writer interface {
	Write(p []byte) (int, error)
	Close() error
}
type third interface {
	Close() error
	Name() string
}
type rw interface {
	reader
	writer
}
type deep interface {
	rw
	reader
	third
}
type own interface {
	reader
	writer
	Close() error
}
type mixed interface {
	reader
	io.WriteCloser
	lib.Closer
}
type conv[T any] interface {
	Conv(T) T
	Close() error
}
type conv2[T any] interface {
	Conv(T) T
	Size() int
}
type both[T any] interface {
	conv[T]
	conv2[T]
}
type ptr[T any] interface {
	*T
	reader
	writer
}

type file struct {
	n    int
	data []byte
}

func (f *file) Read(p []byte) (int, error)  { return copy(p, f.data), nil }
func (f *file) Write(p []byte) (int, error) { f.data = append(f.data, p...); return len(p), nil }
func (f *file) Close() error                { f.n++; return fmt.Errorf("closed %d", f.n) }
func (f *file) Name() string                { return "file" }
func (f *file) Conv(s string) string        { return s + "!" }
func (f *file) Size() int                   { return len(f.data) }

type box[S rw] struct{ s S }

func (b box[S]) shut() error        { return b.s.Close() }
func (b *box[S]) fn() func() error  { return b.s.Close }

type dbox[S deep] struct {
	box[S]
	s2 S
}

func (d dbox[S]) all() string { return fmt.Sprint(d.shut(), d.s2.Close(), d.s2.Name(), d.fn()()) }

func useDeep[S deep](s S) string { return fmt.Sprint(s.Close(), dbox[S]{box[S]{s}, s}.all(), useRW(s)) }
func useRW[S rw](s S) error      { defer s.Close(); return useR(s) }
func useR[S reader](s S) error   { return s.Close() }
func useOwn[S own](s S) error    { _, _ = s.Write([]byte("xy")); return s.Close() }
func useMixed[S mixed](s S) string {
	b := make([]byte, 4)
	n, _ := s.Read(b)
	return fmt.Sprint(n, s.Close())
}
func useBoth[S both[string]](s S) string { return s.Conv("q") + fmt.Sprint(s.Size(), s.Close()) }

type gen[T any, S both[T]] struct {
	s S
	t T
}

func (g gen[T, S]) run() T { return g.s.Conv(g.t) }
func mk[T any, P ptr[T]]() error {
	var t T
	p := P(&t)
	_, _ = p.Write([]byte("z"))
	return p.Close()
}

func main() {
	f := &file{}
	fmt.Println(useDeep(f))
	fmt.Println(useRW(f), useR(f), useOwn(f), useMixed(f))
	fmt.Println(useBoth(f), gen[string, *file]{f, "g"}.run(), mk[file]())
	fmt.Println(box[rw]{f}.shut(), useDeep[deep](f), useRW[own](f))
	fmt.Println(lib.Hold(f).Do(), lib.HoldDeep(f), lib.Shut(f), lib.ShutTwo(f))
}
