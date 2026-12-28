package main

// Go lets a package declare types under predeclared names. C# has those names too, golib's or a global using of the project:
// a literal's `@string` and the package's own string were one spelling (CS0030, CS0539), `error` in package_info.cs was both
// (CS0104), and an alias named int64 was a second `global using int64` (CS1537). The converter renames such a type.

type string []uint8
type error interface{ Fail() string }
type byte struct{ n int }
type int64 = uint8
type float64 = []error

type text struct{ v string }

func (t text) Fail() string  { return t.v }
func (s string) Head() uint8 { return s[0] }
func (b *byte) Inc() byte    { b.n++; return *b }

type list []string
type errs [2]error
type table map[int]string
type back map[byte]error
type pipe chan string
type fn func(string, ...error) (byte, error)
type ptr *byte
type pair[A, B any] struct {
	a A
	b B
}
type both pair[string, error]
type rec struct {
	string
	*byte
	error
	next []map[int]*string
	f    func(error) string
	an   struct{ s string }
	al   int64
	fl   float64
}
type maker interface {
	Make(string) (error, byte)
}
type mk struct{}

func (mk) Make(s string) (error, byte) { return text{s}, byte{len(s)} }
func sum[T ~[]E, E any](t T) int       { return len(t) }
func conv[T string | []uint8](t T) string {
	return string(t)
}
