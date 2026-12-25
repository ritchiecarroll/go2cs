// Slices of types without a size, resliced: made, literal, nil, appended, of an array, through a generic function.
package main

import "fmt"

type Z struct{}
type A0 [0]int
type ZZ struct {
	a Z
	b [0]string
}

func d[T any](name string, s []T) string {
	return fmt.Sprint(name, " ", len(s), " ", cap(s), " ", s == nil)
}

func re[T any](s []T, lo, hi int) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprint("panic: ", r)
		}
	}()
	return d("re", s[lo:hi])
}

func re3[T any](s []T, lo, hi, max int) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprint("panic: ", r)
		}
	}()
	return d("re3", s[lo:hi:max])
}

func main() {
	made := make([]Z, 5)
	madeCap := make([]Z, 2, 9)
	lit := []Z{{}, {}, {}}
	empty := []Z{}
	var nilS []Z
	var arr [4]Z
	app := append(nilS, Z{}, Z{})
	fmt.Println("01", d("made", made), d("made[1:3]", made[1:3]), d("made[:0]", made[:0]), d("made[5:]", made[5:]), d("made[2:4:5]", made[2:4:5]))
	fmt.Println("02", d("cap", madeCap), d("cap[:9]", madeCap[:9]), d("cap[2:]", madeCap[2:]), d("cap[1:1:1]", madeCap[1:1:1]), d("cap[9:9]", madeCap[9:9]))
	fmt.Println("03", d("lit", lit), d("lit[1:]", lit[1:]), d("lit[:0]", lit[:0]), d("lit[3:]", lit[3:]), d("empty", empty), d("empty[:0]", empty[:0]), d("empty[0:0:0]", empty[0:0:0]))
	fmt.Println("04", d("nil", nilS), d("nil[:0]", nilS[:0]), d("nil[0:0]", nilS[0:0]), d("nil[0:0:0]", nilS[0:0:0]), d("nil[:]", nilS[:]), nilS[:] == nil)
	fmt.Println("05", d("arr[:]", arr[:]), d("arr[1:2]", arr[1:2]), d("arr[4:]", arr[4:]), d("arr[:0]", arr[:0]), d("app", app), d("app[1:]", app[1:]), d("app[:0]", app[:0]))
	fmt.Println("06", re(made, 1, 3), re(made, 0, 6), re(nilS, 0, 0), re(nilS, 0, 1), re(empty, 0, 0), re(empty, 1, 1), re(lit, 2, 1), re3(made, 1, 2, 5), re3(nilS, 0, 0, 0), re3(nilS, 0, 0, 1), re3(made, 0, 5, 6))
	fmt.Println("07", re(make([]A0, 3), 1, 2), re([]A0(nil), 0, 0), re(make([]ZZ, 2, 4), 0, 4), re([]ZZ(nil), 0, 0), re([]ZZ{}, 0, 0), re(make([][0]Z, 3), 3, 3), re([]int(nil), 0, 0), re([]int{}, 0, 0), re(make([]int, 2), 1, 2))
	twice := made[1:4][1:2]
	back := made[:0][:5]
	grown := append(made[:1], Z{}, Z{})
	nilApp := append(nilS[:0], Z{})
	fmt.Println("08", d("twice", twice), d("back", back), d("grown", grown), d("nilApp", nilApp), d("nilApp[:0]", nilApp[:0]), len(made), cap(made))
	set := map[string][]Z{"made": made[2:], "nil": nilS[:0]}
	n := 0
	for range made[1:4] {
		n++
	}
	for range nilS[:0] {
		n += 100
	}
	fmt.Println("09", d("set made", set["made"]), d("set nil", set["nil"]), d("missing", set["x"]), d("missing[:0]", set["x"][:0]), n, copy(made[1:], lit), copy(nilS[:0], lit))
	fmt.Println("10", d("conv", []Z(nilS)[:0]), d("string", []byte("")[:0]), d("nil bytes", []byte(nil)[:0]))
}
