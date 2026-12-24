// RuneStringConstraint converts a value of a type parameter that is a string or a slice of runes to []rune and to string,
// as charmbracelet/x/cellbuf's `func runeContainsAny[T string | []rune](r rune, s T) bool` does. C# has no conversion from
// the type parameter, and the package did not build (CS1503), nor what imports it: lipgloss and what is built on it.
package main

import "fmt"

type text interface{ ~string | ~[]rune }

type named string

type runes []rune

func containsAny[T string | []rune](r rune, s T) bool {
	for _, c := range []rune(s) {
		if c == r {
			return true
		}
	}

	return false
}

func toRunes[T text](s T) []rune { return []rune(s) }

func toString[T text](s T) string { return string(s) }

func weigh[T text](s T) (total int) {
	for i, c := range []rune(s) {
		total += i * int(c)
	}

	return total + len(string(s))
}

type buffer[T text] struct{ value T }

func (b buffer[T]) reversed() string {
	source := []rune(b.value)
	result := make([]rune, 0, len(source))

	for i := len(source) - 1; i >= 0; i-- {
		result = append(result, source[i])
	}

	return string(result)
}

func main() {
	fmt.Println(containsAny('é', "héllo"), containsAny('x', "héllo"), containsAny('b', []rune{'a', 'b'}))

	source := []rune("日本é")
	fmt.Println(toRunes("日本é"), toRunes(source), toRunes(named("n")), toRunes(runes(source)))
	fmt.Println(toString("s"), toString(source), toString(named("q")), toString(runes("r")))

	// A slice is the same slice, a string is decoded into a new one.
	shared := toRunes(source)
	shared[0] = 'Z'
	defined := toRunes(runes(source))
	defined[1] = 'Y'
	fmt.Println(string(source), len(toRunes(source[:1])), cap(toRunes(source[:1])))

	fmt.Println(toRunes("a\xffb"), toRunes(""), toRunes("") == nil, toRunes([]rune(nil)) == nil, toRunes(runes(nil)) == nil)
	fmt.Printf("%q %q\n", toString([]rune{'a', 0xD800, 0x110000, -1}), toString([]rune(nil)))
	fmt.Println(weigh("abc"), weigh([]rune("abc")), weigh(named("é")))
	fmt.Println(buffer[string]{"héllo"}.reversed(), buffer[runes]{runes("abc")}.reversed())
}
