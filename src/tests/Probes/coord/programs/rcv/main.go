package main

import "fmt"

type Runes []rune
type Bytes []byte
type Str string

const cs = "cé"

func main() {
	fmt.Println(Runes("aé"), Runes(cs), Runes("a"+cs), Bytes("aé"), Bytes(cs), Bytes("a"+cs))
	fmt.Println([]rune("aé"), []rune(cs), []rune("a"+cs), []byte("aé"))
	var r Runes = Runes(`raw\`)
	s := Str("xé")
	fmt.Println(r, Runes(s), Runes(string(s)), []rune(s), Runes([]rune("q")), string(Runes("wé")))
}
