// Package over has types over an interface under names that C# has too. Such a type has an alias in C#, and a second type that carries its Go
// name for %T and for an assertion: both are written under one name.
package over

import "fmt"

type (
	error  interface{}
	int    interface{}
	record interface{}
	uint   fmt.Stringer
	System interface{}
	Token  interface{}
	plain  interface{}
)

// C# has a namespace of each of these names: an alias of it has another name there.
type (
	math     interface{}
	internal fmt.Stringer
	image    = []uint8
	hash     = struct{ N uint32 }
)

func Image(n uint8) image  { return image{n, n + 1} }
func Sum(image image) hash { return hash{uint32(image[0]) + uint32(image[1])} }

type dec struct{}

// A method may have the name of a type of the package.
func (dec) Token() Token { return 1 }

type Holder struct {
	E error
	I []int
	R map[record]uint
}

func Ints() [3]int              { return [3]int{1, "two", nil} }
func Errors() []error           { return []error{1} }
func Record() (r record)        { return "r" }
func Records() map[int]*record  { return map[int]*record{1: nil} }
func Each(f func(int) uint) any { return f }

func Show() {
	ints := Ints()
	fmt.Printf("%T %T %T %T\n", ints, ints[:], Errors(), Records())
	fmt.Printf("%T %T %T %T\n", []System{1}, []Token{dec{}.Token()}, []plain{2}, [2]uint{})
	fmt.Printf("%T %T %T\n", Each(nil), make(chan error), new(int))
	_, isInts := any(ints).([3]int)
	_, isErrors := any(ints).([3]error)
	_, isAnys := any(ints).([3]any)
	_, isInt := any(7).(int)
	_, isUint := any(7).(uint)
	fmt.Println(isInts, isErrors, isAnys, isInt, isUint)

	fmt.Printf("%T %T %T %v\n", []math{1}, [1]internal{}, map[uint8]image{}, hash{4})

	switch any(Errors()).(type) {
	case []int, []record, []any:
		fmt.Println("another type")
	case []error:
		fmt.Println("[]error")
	}
}
