package ucomplex128

import "example.com/pnm/x/complex128"
import "fmt"

type s struct{ F *complex128.T }

func Do(p []byte, r rune2, e2 error2) {
	xs := []str{"a", "b"}
	ys := [2]integer{1, 2}
	ch := make(chan integer, 1)
	ch <- 3
	m := map[str]iface{"a": 1}
	fmt.Println(s{&complex128.T{V: 1}}.F.V, xs, ys, <-ch, m, r, e2, p, any(u8(3)), any(u16(4)), any(c128(2)), any(up(3)))
}
