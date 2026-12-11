// A package-level var initializer converted after a function: its func literal switches on a local the
// literal itself declares. Go evaluates the tag once, so a write to the tag in a case body cannot change
// which later label matches. The converter reads the tag in place only when nothing can write it between
// the label tests, and it decides that by walking the enclosing function. Before 2026-12-09 the enclosing
// function named for an initializer was the last function converted, which holds none of the literal's
// locals, so an address-taken or closure-written tag was read in place.
package main

import "fmt"

type counter struct{ n int }

// bump is converted before every initializer below, and declares neither tag nor p.
func (c *counter) bump(by int) int {
	c.n += by
	return c.n
}

// The tag's address is taken and the first case body writes through the pointer. The fallthrough makes the
// converted switch a chain of standalone tests, and the later chain tests its labels again after that body ran.
var viaPointer = func() (r string) {
	tag := 1
	p := &tag

	switch tag {
	case 1:
		*p = 2
		r += "one "
	case 4:
		r += "four "
		fallthrough
	case 5:
		r += "five "
	case 2:
		r += "two "
	}

	return r + fmt.Sprint(tag)
}()

// A closure writes the tag from the first case body.
var viaClosure = func() (r string) {
	tag := 1
	set := func(v int) { tag = v }

	switch tag {
	case 1:
		set(2)
		r += "one "
	case 4:
		r += "four "
		fallthrough
	case 5:
		r += "five "
	case 2:
		r += "two "
	}

	return r + fmt.Sprint(tag)
}()

// Nothing can write the tag: read in place or through a temp, the answer is Go's.
var plain = func() string {
	tag := 2

	switch tag {
	case 1:
		return "one"
	case 2:
		return "two"
	}

	return "none"
}()

// A local func literal that is only ever called.
var onlyCalled = func() int {
	double := func(i int) int { return i * 2 }
	return double(3)
}()

func main() {
	c := &counter{}
	fmt.Println("viaPointer:", viaPointer)
	fmt.Println("viaClosure:", viaClosure)
	fmt.Println("plain:", plain)
	fmt.Println("onlyCalled:", onlyCalled)
	fmt.Println("bump:", c.bump(2))
}
