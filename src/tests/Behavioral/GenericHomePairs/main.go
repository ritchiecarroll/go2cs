// A value type of another package is given as a type argument, under a constraint of that package, where the type or
// the interface is generic. The other package never converts one to the other, so it has to publish the pair itself.
package main

import (
	"fmt"

	"go2cs/GenericHomePairs/lib"
)

// mul is this package's own type under the other package's interface.
type mul struct{}

func (mul) Merge(a, b int) int { return a*10 + b }

// longer is a generic type of this package, whose method the other package's generic reaches at run time.
type longer[S ~string] struct{ calls *int }

func (l longer[S]) Merge(a, b S) S {
	if l.calls != nil {
		*l.calls++
	}
	if len(b) > len(a) {
		return b
	}
	return a
}

func reduceWith[E any](es ...E) E { return lib.Reduce[lib.Last[E]](es...) }

func main() {
	fmt.Println(lib.Reduce[lib.Add](1, 2, 3), lib.Reduce[mul](1, 2, 3))
	fmt.Println(lib.Reduce[lib.Pick](&lib.Node{ID: 4}, &lib.Node{ID: 9}, &lib.Node{ID: 2}).ID)
	fmt.Println(lib.Call(lib.Tag[int]{K: 7}), lib.Call(lib.Tag[string]{K: "s"}), lib.Call(&lib.Counter{N: 3}))
	fmt.Println(lib.Reduce[lib.Last[string]]("a", "b"), reduceWith(1.5, 2.5))
	fmt.Println(lib.Reduce[lib.Flip[int, mul]](1, 2, 3))
	fmt.Println(lib.Reduce[longer[string]]("ab", "c", "def"), lib.Reduce[lib.Flip[string, longer[string]]]("ab", "cd"))
	fmt.Println(lib.Reduce[lib.Maps[string, int]](map[string]int{"a": 1}, map[string]int{"a": 2, "b": 3}))
	fmt.Println(lib.Index[lib.Pair[int, string]](lib.Pair[int, string]{V: 1, K: "a"}, lib.Pair[int, string]{V: 2, K: "b"}))
	fmt.Println(lib.All[lib.Seq[int]]([]int{3, 4}), lib.All[lib.Words]([]string{"x", "y"}))
	fmt.Println(lib.All[lib.Named[bool]](lib.Named[bool]{Seq: lib.Seq[bool]{true}}))
	fmt.Println(lib.Title[lib.Seq[int]](lib.Seq[int]{1, 2}))

	// The same pairs held as interface values keep the type's own identity.
	var p lib.Plain = lib.Tag[int]{K: 1}
	_, isTag := p.(lib.Tag[int])
	fmt.Println(isTag, p == lib.Plain(lib.Tag[int]{K: 1}), p.Name())
	var m lib.Merger[int] = lib.Add{}
	fmt.Printf("%T %T %d\n", p, m, m.Merge(4, 5))
	var l lib.Lister[string] = lib.Words{"w"}
	fmt.Printf("%T %v\n", l, l.At(0))
}
