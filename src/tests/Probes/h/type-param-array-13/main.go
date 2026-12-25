package main

import "fmt"

type holder[B ~[3]int] struct {
	n   int
	row B
}

type crow [3]int

type cholder struct {
	n   int
	row crow
}

func field[B ~[3]int](h holder[B], v int) string {
	q := &h.row[2]
	*q = v
	return fmt.Sprint(h)
}

func fieldPtr[B ~[3]int](h *holder[B], v int) {
	q := &h.row[2]
	*q = v
}

func sliceElem[B ~[3]int](ss []B, v int) string {
	q := &ss[1][2]
	*q = v
	return fmt.Sprint(ss)
}

func local[A ~[2]B, B ~[3]int](a A, v int) string {
	q := &a[1][2]
	*q = v
	return fmt.Sprint(a)
}

func concreteField(h cholder, v int) string {
	q := &h.row[2]
	*q = v
	return fmt.Sprint(h)
}

func main() {
	fmt.Println("field:", field(holder[[3]int]{row: [3]int{0, 0, 0}}, 9))
	hp := &holder[[3]int]{row: [3]int{0, 0, 0}}
	fieldPtr(hp, 8)
	fmt.Println("field ptr:", *hp)
	fmt.Println("slice elem:", sliceElem([][3]int{{}, {}}, 7))
	fmt.Println("local:", local([2][3]int{}, 6))
	fmt.Println("local struct:", localStruct(holder[[3]int]{row: [3]int{0, 0, 0}}, 4))
	fmt.Println("field of slice elem:", elemOfFieldSlice([]holder[[3]int]{{row: [3]int{0, 0, 0}}, {row: [3]int{0, 0, 0}}}, 3))
	fmt.Println("concrete:", concreteField(cholder{}, 5))
}

func localStruct[B ~[3]int](h0 holder[B], v int) string {
	h := h0
	q := &h.row[2]
	*q = v
	return fmt.Sprint(h, h0)
}

func elemOfFieldSlice[B ~[3]int](hs []holder[B], v int) string {
	q := &hs[1].row[2]
	*q = v
	return fmt.Sprint(hs)
}

func concreteSlice(ss []crow, v int) string {
	q := &ss[1][2]
	*q = v
	return fmt.Sprint(ss)
}

func concreteFieldPtr(h *cholder, v int) {
	q := &h.row[2]
	*q = v
}
