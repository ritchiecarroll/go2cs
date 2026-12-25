package main

import (
	"fmt"
	"strings"
)

const ok = "konst"
const bad = "ab\xfe"

func f(s string) int     { return len(s) }
func g(a any) string     { return fmt.Sprint(a) }
func h[T any](t T) string { return fmt.Sprintf("%T", t) }

func main() {
	fmt.Println("01", ok[1:3], ok[1], ok[:2]+"x")
	a := bad[1:]
	fmt.Println("02", len(a), a[1], f(bad[2:]), a)
	fmt.Println("03", strings.Contains("xab\xfey", bad), strings.HasPrefix(bad, "ab"), bad[:2] == "ab")
	for i, r := range bad {
		fmt.Print(i, r, " ")
	}
	for _, c := range []byte(bad) {
		fmt.Print(c, " ")
	}
	fmt.Println("04")
	m := map[string]int{bad: 1, "ab": 2}
	fmt.Println("05", m["ab\xfe"], m[string([]byte{'a', 'b', 0xfe})], len(m))
	switch s := string([]byte{'a', 'b', 0xfe}); s {
	case bad:
		fmt.Println("06 yes")
	default:
		fmt.Println("06 no")
	}
	var x any = bad
	fmt.Println("07", x == any("ab\xfe"), x.(string) == bad, len(g(bad)), h(bad))
	st := struct{ s string }{bad}
	fmt.Println("08", len(st.s), st.s == bad, []string{bad}[0] == bad, [1]string{bad} == [1]string{"ab\xfe"})
	const j = bad + "\xff" + ok
	fmt.Println("09", len(j), j[3], []rune(j)[2], len([]rune(j)))
	fmt.Printf("10 %q %x\n", bad, j)
	b := append([]byte(nil), bad...)
	n := copy(b, "\xfd\xfc")
	fmt.Println("11", b, n)
	c := make(chan string, 1)
	c <- bad
	fmt.Println("12", <-c == bad, bad < "ab\xff", bad > "abz", min(bad, "b") == bad)
	func(ss ...string) { fmt.Println("13", len(ss[0]), ss[0][2]) }(bad)
	r := strings.NewReplacer("\xfe", "!")
	fmt.Println("14", r.Replace(bad), strings.Index(bad, "\xfe"))
	raw := `a\xfe` + "\xfe"
	fmt.Println("15", len(raw), raw[5])
	raw += "\x80"
	fmt.Println("16", len(raw), raw[6], raw[5:] == "\xfe\x80")
	var e error = fmt.Errorf("e\xfe %s", bad)
	fmt.Println("17", len(e.Error()))
	lbl := "é\x00\u00e9\U0001F600\x7f\101"
	fmt.Println("18", len(lbl), []byte(lbl))
	const mixed = "é\xc3"
	fmt.Println("19", len(mixed), len(mixed+"\xa9"), mixed+"\xa9" == "éé")
}
