package main

import "fmt"

type inn struct{ n int }

var kept *inn

func (i *inn) Keep() int { i.n++; kept = i; return kept.n }

type lck = inn
type byAlias struct{ *lck }
type byName struct{ *inn }
type byValue struct{ lck }

func main() {
	var k interface{ Keep() int } = byAlias{&inn{40}}
	fmt.Println(k.Keep(), k.Keep(), kept.n)
	a := byAlias{&inn{1}}
	k = &a
	fmt.Println(k.Keep(), a.n, kept == a.lck)
	k = byName{&inn{5}}
	fmt.Println(k.Keep(), kept.n)
	v := byValue{inn{7}}
	k = &v
	fmt.Println(k.Keep(), v.n, kept == &v.lck)
	k2, ok := any(a).(interface{ Keep() int })
	fmt.Println(ok, k2.Keep(), a.n)
}
