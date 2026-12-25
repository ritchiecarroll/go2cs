// Joined string literals, and a literal in parentheses, converted to defined byte and rune slices.
package main

import "fmt"

type (
	nb     byte
	nr     rune
	bytesT []byte
	runesT []rune
	nbs    []nb
	nrs    []nr
	str    string
)

const (
	cu     = "cu"
	cs str = "cs"
)

func (b bytesT) String() string { return "B" + string(b) }

func takeB(b bytesT) int   { return len(b) }
func takeR(r runesT) int   { return len(r) }
func giveB() bytesT        { return bytesT("gi" + "ve") }
func giveR() runesT        { return runesT(("gé" + "r")) }
func show(xs ...any) string { return fmt.Sprint(xs...) }

func main() {
	// 1: two and three leaves, each target
	fmt.Println(1, []byte(bytesT("a"+"b")), []rune(runesT("c"+"d"+"é")), nbs("e"+"f"), nrs("g"+"h"+"i"), []nb("j"+"k"), []nr("l"+"m"))

	// 2: parentheses around a literal, around a join and inside one
	fmt.Println(2, []byte(bytesT(("p"))), []rune(runesT((("q")))), nbs(("r" + "s")), nrs("t"+("u"+"v")), []nb(("w")), []nr(("x") + "y"))

	// 3: raw literals, escapes, the empty string, a byte that is not text
	fmt.Println(3, []byte(bytesT(`a\n`+"\n")), []rune(runesT("\t"+`é`)), len(bytesT(""+"")), len(runesT((""))), []byte(bytesT("\xff"+"a")), []rune(runesT("\xff"+"a")), nbs("\x80"+"\x81"))

	// 4: lengths and indexes: bytes and runes of the same text differ
	fmt.Println(4, len(bytesT("é"+"é")), len(runesT("é"+"é")), bytesT("ab"+"cd")[1], runesT("é"+"ü")[1], nbs("ab"+"c")[2], string(runesT("h"+"é"+"l")), string(bytesT("x"+"y")[1:]))

	// 5: as an argument, a result, a method receiver, in a literal, under append, range and copy
	m := map[string]bytesT{"k": bytesT("m" + "v")}
	s := [][]nr{nrs("a" + "b"), []nr(("c"))}
	dst := append(bytesT("d"+"s"), bytesT("t"+"!")...)
	n := 0
	for _, r := range runesT("é" + "é" + "é") {
		n += int(r)
	}
	buf := make(bytesT, 2)
	c := copy(buf, bytesT("co"+"py"))
	fmt.Println(5, takeB(bytesT("ar"+"g")), takeR(runesT(("é"+"é"))), giveB(), giveR(), bytesT("re"+"cv").String(), m["k"], s, dst, n, c, buf)

	// 6: constants and variables in the join, which are not literal leaves
	v := "v"
	fmt.Println(6, []byte(bytesT(cu+"x")), []rune(runesT("x"+cu)), []byte(bytesT(cs+"y")), nbs(cu+cu), []byte(bytesT(v+"z")), []rune(runesT((v))), nrs(str("q")+cs), show(bytesT(cu), runesT(cs)))

	// 7: the unnamed slices beside them
	fmt.Println(7, []byte("a"+"b"), []rune(("c")+"d"), string([]byte(("e"))), len([]rune("é"+"é")))
}
