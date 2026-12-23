// A defined func type states the array lengths of its whole signature on its declaration, the results' and a func-typed
// parameter's as well as the parameters'. A value of the type has the lengths from its function, and a field, a type
// argument or a nil value has only the type, so with none stated there reflect had two types of one name:
// `field.Type == reflect.TypeOf(value)` was false, and a map keyed by reflect.Type did not find the value's.
package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
)

type hashFunc func([]byte) [32]byte

type options struct {
	Hash hashFunc
	Name string
}

// apply sets the field of the option's type, as an options package does.
func apply(o *options, opts ...any) {
	v := reflect.ValueOf(o).Elem()
	for _, x := range opts {
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).Type() == reflect.TypeOf(x) {
				v.Field(i).Set(reflect.ValueOf(x))
			}
		}
	}
}

type (
	single  func() [2]int
	paired  func(int) ([2]int, error)
	pointed func() *[2]int
	nested  func([2][3]int) [2][3]int
	named   func() (r [2]int)
	taking  func(f func([2]int) int)
	giving  func(f func() [2]int)
	inner   func() func() [2]int
	both    func(p [2]int, f func([3]int) [4]int) [5]int
	inside  func() [][2]int
	plain   func(int) int
)

type fields struct {
	Single  single
	Paired  paired
	Pointed pointed
	Nested  nested
	Named   named
	Taking  taking
	Giving  giving
	Inner   inner
	Both    both
	Inside  inside
	Plain   plain
}

type generic[T any] func(T) [2]T

func (g generic[T]) second(v T) T { return g(v)[1] }

// The lengths of a type argument are the value's to state, and the rest is the declaration's.
type (
	over[T any]    func(T) (T, [2]int)
	arrayOf[T any] func() [2]T
	apart          func(a [3]int, b [2]int)
)

func over3(a [3]int) ([3]int, [2]int) { return a, [2]int{} }
func over4(a [4]int) ([4]int, [2]int) { return a, [2]int{} }
func first[T any](a T, b [2]int)      {}
func array3() [2][3]int               { return [2][3]int{} }
func array4() [2][4]int               { return [2][4]int{} }

func twice[T any](v T) [2]T { return [2]T{v, v} }

type byValue struct{ n int }

func (w byValue) pair(n int) [2]int { return [2]int{w.n, n} }

type byPointer[T any] struct{ v T }

func (x *byPointer[T]) pair(n T) [2]T { return [2]T{x.v, n} }

func locally() {
	type local func(int) [3]int
	type holder struct{ f local }
	f := local(func(n int) [3]int { return [3]int{n} })
	fmt.Println(reflect.TypeOf(holder{}).Field(0).Type == reflect.TypeOf(f), reflect.TypeOf(f), f(4))
}

func main() {
	var h hashFunc = sha256.Sum256
	var o options
	apply(&o, h, "sum")
	fmt.Println(o.Hash != nil, o.Name, o.Hash([]byte("abc")) == sha256.Sum256([]byte("abc")))
	registry := map[reflect.Type]string{reflect.TypeFor[hashFunc](): "hash"}
	fmt.Println(registry[reflect.TypeOf(h)], registry[reflect.TypeOf(hashFunc(nil))])
	fmt.Println(reflect.Append(reflect.ValueOf([]hashFunc{}), reflect.ValueOf(h)).Len())
	hashes := map[string]hashFunc{}
	reflect.ValueOf(hashes).SetMapIndex(reflect.ValueOf("sum"), reflect.ValueOf(h))
	fmt.Println(len(hashes))

	var zero fields
	full := fields{
		Single:  func() [2]int { return [2]int{} },
		Paired:  func(int) ([2]int, error) { return [2]int{}, nil },
		Pointed: func() *[2]int { return nil },
		Nested:  func(p [2][3]int) [2][3]int { return p },
		Named:   func() (r [2]int) { return },
		Taking:  func(f func([2]int) int) {},
		Giving:  func(f func() [2]int) {},
		Inner:   func() func() [2]int { return nil },
		Both:    func(p [2]int, f func([3]int) [4]int) (r [5]int) { return },
		Inside:  func() [][2]int { return nil },
		Plain:   func(n int) int { return n },
	}
	v, z := reflect.ValueOf(full), reflect.ValueOf(zero)
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		value, empty := reflect.TypeOf(v.Field(i).Interface()), reflect.TypeOf(z.Field(i).Interface())
		fmt.Println(field.Name, field.Type, field.Type == value, field.Type == empty, v.Field(i).Type() == value, value.AssignableTo(field.Type))
	}

	fmt.Println(reflect.TypeFor[single]().Out(0).Len(), reflect.TypeFor[paired]().Out(0), reflect.TypeFor[pointed]().Out(0), reflect.TypeFor[nested]().Out(0))
	fmt.Println(reflect.TypeFor[taking]().In(0), reflect.TypeFor[giving]().In(0), reflect.TypeFor[inner]().Out(0))
	fmt.Println(reflect.TypeFor[both]().In(0), reflect.TypeFor[both]().In(1), reflect.TypeFor[both]().Out(0))

	w, x := byValue{1}, byPointer[int]{2}
	for i, g := range []generic[int]{twice[int], w.pair, x.pair, func(n int) [2]int { return [2]int{n, 4} }} {
		fmt.Println(i, reflect.TypeOf(g) == reflect.TypeFor[generic[int]](), g.second(5), g(6))
	}
	fmt.Println(reflect.TypeFor[generic[string]]().Out(0), reflect.TypeFor[generic[string]]() == reflect.TypeFor[generic[int]]())
	locally()

	o3, o4 := reflect.TypeOf(over[[3]int](over3)), reflect.TypeOf(over[[4]int](over4))
	fmt.Println(o3.In(0), o3.Out(0), o3.Out(1), o4.In(0), o4.Out(0), o4.Out(1), o3 == o4)
	a3, a4 := reflect.TypeOf(arrayOf[[3]int](array3)), reflect.TypeOf(arrayOf[[4]int](array4))
	fmt.Println(a3.Out(0), a4.Out(0), a3 == a4)
	fmt.Println(reflect.TypeOf(apart(first[[3]int])) == reflect.TypeFor[apart]())

	made := reflect.MakeFunc(reflect.TypeFor[single](), func([]reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf([2]int{7, 8})}
	})
	fmt.Println(made.Type() == reflect.TypeFor[single](), made.Interface().(single)())
}
