package main

import "fmt"

type text interface{ ~string | ~[]rune }
type named string
type runes []rune
type char rune

func containsAny[T string | []rune](r rune, s T) bool {
	for _, c := range []rune(s) {
		if c == r {
			return true
		}
	}
	return false
}

func toRunes[T text](s T) []rune              { return []rune(s) }
func toString[T text](s T) string             { return string(s) }
func toBytes[T ~string | ~[]byte](s T) []byte { return []byte(s) }
func str[T ~string | ~[]byte](s T) string     { return string(s) }
func only[T ~string](s T) int                 { return len([]rune(s)) }
func onlyR[T ~[]rune](s T) string             { r := []rune(s); r[0] = 'X'; return string(r) }
func each[T text](s T) (n int) {
	for i, c := range []rune(s) {
		n += i * int(c)
	}
	return
}

func main() {
	fmt.Println(containsAny('é', "héllo"), containsAny('x', "héllo"), containsAny('b', []rune{'a', 'b'}))
	src := []rune("日本é")
	fmt.Println(toRunes("日本é"), toRunes(src), toRunes(named("n")), toRunes(runes(src)), toString(src), toString(named("q")))
	shared := toRunes(src)
	shared[0] = 'Z'
	fmt.Println(string(src), len(src), cap(toRunes(src[:1])))
	fmt.Println(toBytes("é"), toBytes([]byte{1, 2}), str([]byte("zz")), only(named("日本")), onlyR(runes("abc")), each("abc"), each([]rune("abc")))
	fmt.Println(toRunes("a\xffb"), toRunes(""), toRunes([]rune(nil)) == nil, toRunes(runes(nil)) == nil)
}
