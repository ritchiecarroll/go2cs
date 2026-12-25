package main

import "fmt"

type Runes []rune

type Bytes []byte

type myByte byte

type MyBytes []myByte

const pre = "p/"

func takes(b Bytes, r Runes) int { return len(b)*100 + len(r) }

func main() {
	fmt.Println(string(Runes("a" + "é")), len(Runes("a"+"é")), len(Bytes("a"+"é")))
	fmt.Println([]myByte("a"+"b"), MyBytes("c"+"d"), []byte("e"+"f"))
	fmt.Println(Runes(("p")), Bytes(("q")), []rune(("r")), []byte(("s")), []myByte(("t")))
	fmt.Println(Runes(("p" + "p")), Bytes(("q" + "q")), Runes("a"+("b"+"c")))
	fmt.Println(string(Runes(pre+"b")), string(Bytes(pre+"b")), Runes(pre+"b"+"c")[3])
	fmt.Println(string(Bytes("\xff"+"a")) == "\xffa", len(Runes("\xff"+"a")), Runes("\xff" + "a")[0])
	fmt.Println(takes(Bytes("a"+"b"), Runes("c"+"d"+"e")))
	var none Runes = Runes("" + "")
	fmt.Println(none == nil, len(none), string(Runes(`a`+"b")))
}
