package lib

// Types under predeclared names, which no other package can write but every one can hold.

type error interface{ Fail() int }
type string []uint8
type int64 struct{ N int }
type float64[T any] struct{ V T }
type byte = int64

type Bad struct{ int64 }

func (b Bad) Fail() int { return b.N }

func (i int64) Name() uint8 { return 'n' }
func (f float64[T]) Get() T { return f.V }

func New(n int) error       { return Bad{int64{n}} }
func Text(s []uint8) string { return string(s) }
func Many() ([]error, map[int]string, *int64) {
	return []error{New(1)}, map[int]string{1: string("abc")}, &int64{5}
}
func Gen() float64[int]             { return float64[int]{4} }
func Do(f func(string) error) error { return f(string("do")) }
func Byte() byte                    { return byte{6} }

type Holder struct {
	E error
	S string
	F float64[string]
	int64
}

var Zero error
