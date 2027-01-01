package main

import "fmt"

type W struct{ buf []byte }

func (w *W) fill() []byte { w.buf[0] = 'X'; return w.buf }
func (w *W) i() int       { w.buf[0] = 'X'; return 0 }

func tag(b []byte, w *W) string {
	switch string(b) {
	case string(w.fill()):
		return "fill"
	case "abcd":
		return "abcd"
	}
	return "none"
}

func local(b []byte, w *W) string {
	s := string(b)
	switch s {
	case string(w.fill()):
		return "fill"
	case "abcd":
		return "abcd"
	}
	return "none"
}

func later(b []byte, w *W) string {
	switch string(b) {
	case "zz", string(w.fill()[1:]):
		return "fill"
	case "Xbcd":
		return "new"
	case "abcd":
		return "abcd"
	}
	return "none"
}

func index(b []byte, w *W) string {
	s := string(b)
	switch s {
	case string(b[w.i():]):
		return "fill"
	case "abcd":
		return "abcd"
	}
	return "none"
}

func pure(b, c []byte) string {
	switch string(b) {
	case string(c), string(c[1:]):
		return "c"
	case "abcd":
		return "abcd"
	}
	return "none"
}

func main() {
	for _, f := range []func([]byte, *W) string{tag, local, later, index} {
		b := []byte("abcd")
		fmt.Println(f(b, &W{b}), string(b))
	}
	fmt.Println(pure([]byte("abcd"), []byte("xabcd")))
}
