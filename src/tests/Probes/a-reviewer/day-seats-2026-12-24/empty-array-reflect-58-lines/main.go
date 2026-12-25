// An empty array whose element is a defined array type, asked for its lengths through reflect and fmt.
package main

import (
	"fmt"
	"reflect"
)

type Pair [2]int

type Trio [3]int

type Grid [2][3]int

type Row [2]Pair

type None [0]Pair

type Hold struct {
	Pairs [0]Pair
	N     int
}

type Deep struct {
	A [3][0]Pair
	B [0][2]int
	C [0]Grid
	D *[0]Pair
	E [][0]Pair
	F map[string][0]Pair
	G [0]*Pair
	H [0]struct{ P Pair }
	I [0][0]Pair
	J [2][0][2]Pair
	K [0]Row
	L None
	M [0]None
	O [1][0]Trio
}

type Box[T any] struct {
	Z [0]T
	Y [0][2]T
	X [1][0]T
	W []T
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

// lens walks a type through its arrays, slices, pointers and maps and writes every array's length.
func lens(t reflect.Type) string {
	s := t.String() + ":"
	for {
		switch t.Kind() {
		case reflect.Array:
			s += fmt.Sprint(" ", t.Len())
		case reflect.Slice, reflect.Pointer, reflect.Map:
			s += " ."
		default:
			return s + fmt.Sprint(" size ", t.Size())
		}
		t = t.Elem()
	}
}

// vlens walks a value the same way, as far as it has elements.
func vlens(v reflect.Value) string {
	s := v.Type().String() + ":"
	for v.Kind() == reflect.Array {
		s += fmt.Sprint(" ", v.Len(), "/", v.Type().Len())
		if v.Len() == 0 {
			s += " elem " + lens(v.Type().Elem())
			break
		}
		v = v.Index(0)
	}
	return s
}

func fields(x any) string {
	v := reflect.ValueOf(x)
	s := ""
	for i := range v.NumField() {
		f := v.Field(i)
		s += fmt.Sprintf("\n     %s T{%s} V{", v.Type().Field(i).Name, lens(f.Type()))
		switch f.Kind() {
		case reflect.Array:
			s += vlens(f)
		case reflect.Pointer:
			s += "new " + vlens(reflect.New(f.Type().Elem()).Elem())
		case reflect.Slice:
			s += "made " + vlens(reflect.MakeSlice(f.Type(), 1, 1).Index(0))
		case reflect.Map:
			s += "zero " + vlens(reflect.Zero(f.Type().Elem()))
		}
		s += "}"
	}
	return s
}

func u0001() string {
	var h Hold
	v := reflect.ValueOf(h)
	return fmt.Sprint(v.Field(0).Len(), v.Field(0).Type(), v.Field(0).Type().Len(), v.Field(0).Type().Elem().Len(), v.Type().Field(0).Type.Elem(), fmt.Sprintf(" %v %+v %#v %T", h, h, h, h.Pairs))
}

func u0002() string { return fields(Deep{}) }

func u0003() string {
	return fields(Deep{D: &[0]Pair{}, E: [][0]Pair{{}}, F: map[string][0]Pair{"a": {}}, J: [2][0][2]Pair{}})
}

func u0004() string { return fields(Box[Pair]{}) + fields(Box[Grid]{}) + fields(Box[int]{}) + fields(Box[[2]int]{}) }

func u0005() string {
	var d Deep
	return fmt.Sprintf("%v|%+v|%#v", d, d, d)
}

func u0006() string {
	a, b, c, d := [0]Pair{}, [0]Trio{}, [0][2]int{}, [3][0]Pair{}
	s := fmt.Sprintf("%T %T %T %T %v %#v %#v %#v %#v", a, b, c, d, a, a, b, c, d)
	return s + fmt.Sprint(" ", any(a) == any(a), any(a) == any(b), any(a) == any(c), any(c) == any([0][2]int{}), any(c) == any([0][3]int{}), any(d) == any([3][0]Pair{}), any(d) == any([3][0]Trio{}))
}

func u0007() string {
	s := ""
	for _, x := range []any{[0]Pair{}, [0]Trio{}, [0][2]int{}, [0][3]int{}, [3][0]Pair{}, [0]Grid{}, [0]Row{}, None{}, [0]None{}, &[0]Pair{}, [][0]Pair{}, [0]*Pair{}} {
		switch x.(type) {
		case [0]Pair:
			s += "pair "
		case [0]Trio:
			s += "trio "
		case [0][2]int:
			s += "two "
		case [0][3]int:
			s += "three "
		case [3][0]Pair:
			s += "3x0 "
		case [0]Grid:
			s += "grid "
		case [0]Row:
			s += "row "
		case None:
			s += "none "
		case [0]None:
			s += "0none "
		case *[0]Pair:
			s += "ptr "
		case [][0]Pair:
			s += "slice "
		default:
			s += "- "
		}
	}
	return s
}

func u0008() string {
	p, t := reflect.TypeFor[Pair](), reflect.TypeFor[Trio]()
	a := reflect.ArrayOf(0, p)
	aa := reflect.ArrayOf(3, a)
	s := fmt.Sprint(lens(a), "; ", lens(aa), "; ", a == reflect.TypeFor[[0]Pair](), aa == reflect.TypeFor[[3][0]Pair](), a == reflect.ArrayOf(0, t), a == reflect.TypeFor[None](), reflect.ArrayOf(0, reflect.TypeFor[[2]int]()) == reflect.TypeFor[[0][2]int](), a == reflect.TypeFor[Hold]().Field(0).Type)
	z := reflect.Zero(a)
	n := reflect.New(aa).Elem()
	return s + fmt.Sprint("; ", vlens(z), "; ", vlens(n), "; ", z.Interface() == any([0]Pair{}), n.Interface() == any([3][0]Pair{}), fmt.Sprintf(" %#v %#v", z.Interface(), n.Interface()))
}

func u0009() string {
	a := reflect.TypeFor[[0]Pair]()
	s := fmt.Sprint(lens(reflect.SliceOf(a)), "; ", lens(reflect.PointerTo(a)), "; ", lens(reflect.MapOf(reflect.TypeFor[string](), a)), "; ", lens(reflect.MapOf(a, a)), "; ")
	st := reflect.StructOf([]reflect.StructField{{Name: "P", Type: a}, {Name: "Q", Type: reflect.TypeFor[[2][0]Trio]()}, {Name: "R", Type: reflect.TypeFor[[0][2]int]()}})
	v := reflect.New(st).Elem()
	return s + fmt.Sprint(st, " ", st.Size(), " ", vlens(v.Field(0)), "; ", vlens(v.Field(1)), "; ", vlens(v.Field(2)), fmt.Sprintf("; %v %#v", v.Interface(), v.Field(0).Interface()))
}

func u0010() string {
	m := map[any]string{[0]Pair{}: "pair", [0]Trio{}: "trio", [0][2]int{}: "two", [3][0]Pair{}: "3x0", None{}: "none"}
	k := map[[0]Pair]int{{}: 1}
	k[[0]Pair{}]++
	return fmt.Sprint(len(m), m[[0]Pair{}], m[[0]Trio{}], m[[0][2]int{}], m[[0][3]int{}] == "", m[[3][0]Pair{}], m[None{}], m[reflect.Zero(reflect.TypeFor[[0]Pair]()).Interface()], k, reflect.DeepEqual([0]Pair{}, [0]Pair{}), reflect.DeepEqual([0]Pair{}, [0]Trio{}), reflect.DeepEqual(Hold{}, Hold{N: 0}), reflect.DeepEqual(Deep{}, Deep{}))
}

func u0011() string {
	a := reflect.TypeFor[[0]Pair]()
	v := reflect.ValueOf([0]Pair{})
	p := reflect.ValueOf(&[0]Pair{})
	s := fmt.Sprint(a.Comparable(), a.ConvertibleTo(reflect.TypeFor[None]()), a.AssignableTo(reflect.TypeFor[None]()), a.ConvertibleTo(reflect.TypeFor[[0]Trio]()), v.Convert(reflect.TypeFor[None]()).Type(), " ", p.Elem().Len(), p.Type().Elem().Elem().Len(), p.Elem().CanSet(), " ", vlens(p.Elem()))
	sl := reflect.Append(reflect.MakeSlice(reflect.SliceOf(a), 0, 2), v, reflect.Zero(a))
	x, ok := sl.Index(1).Interface().([0]Pair)
	return s + fmt.Sprint("; ", sl.Len(), vlens(sl.Index(0)), ok, len(x), fmt.Sprintf(" %v %T", sl.Interface(), sl.Interface()))
}

func u0012() string { return fmt.Sprint(reflect.ValueOf([0]Pair{}).Index(0)) }

func u0013() string {
	var h Hold
	v := reflect.ValueOf(&h).Elem()
	v.Field(0).Set(reflect.ValueOf([0]Pair{}))
	v.Field(1).SetInt(4)
	var x any = h.Pairs
	y, ok := x.([0]Pair)
	_, no := x.([0]Trio)
	return fmt.Sprint(h, len(y), ok, no, vlens(v.Field(0)), " ", lens(reflect.TypeOf(x)), " ", reflect.TypeOf(x) == reflect.TypeOf(h.Pairs), reflect.ValueOf(x).Type() == v.Field(0).Type())
}

func u0014() string {
	one := [1]Pair{{1, 2}}
	two := [2][1]Trio{}
	return fmt.Sprint(vlens(reflect.ValueOf(one)), "; ", vlens(reflect.ValueOf(two)), "; ", vlens(reflect.ValueOf([1][0]Pair{})), "; ", vlens(reflect.ValueOf([0][1]Pair{})), "; ", vlens(reflect.ValueOf(Row{})), "; ", vlens(reflect.ValueOf([0]Row{})), fmt.Sprintf("; %T %T %#v", [1][0]Pair{}, [0][1]Pair{}, [0]Row{}))
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
}
