// Package lib writes the anonymous structs that AnonStructAssertFieldTypes asks for by another package's spelling.
package lib

func Exported() any { return struct{ X, Y int }{1, 2} }

func Unexported() any { return struct{ x, Y int }{1, 2} }

func NilPointer() any {
	return struct {
		Val  int
		Next *struct{ Val int }
	}{Val: 3}
}

func NilPointerUnexported() any {
	return struct {
		Val  int
		Next *struct{ val int }
	}{Val: 4}
}

// IsUnexported asks for the struct Unexported wrote, in the package that wrote it.
func IsUnexported(x any) (int, bool) {
	v, ok := x.(struct{ x, Y int })
	return v.x + v.Y, ok
}

type Stone struct{ Weight int }

func (s Stone) Heft() int { return s.Weight }

func Interface(v interface{ Heft() int }) any { return struct{ V interface{ Heft() int } }{v} }

func UnexportedMethod() any { return struct{ V interface{ drop() } }{} }

func Drop(x any) bool {
	_, ok := x.(struct{ V interface{ drop() } })
	return ok
}

func Signatures() any {
	return struct {
		V interface {
			Digest([2]byte) [4]byte
			Notify(chan<- int)
		}
	}{}
}
