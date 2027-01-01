package main

import (
	"fmt"
	"regexp"
)

type codec interface{ encode(s string) string }
type plain struct{}
type async struct{}

func (plain) encode(s string) string {
	if spaces == nil {
		fmt.Println("no pattern yet")
		return s
	}
	return spaces.ReplaceAllString(s, "_")
}
func (async) encode(s string) string {
	c := make(chan string)
	go func() { c <- plain{}.encode(s) }()
	return <-c
}

func title(c codec) string { return c.encode("a b c") }

var codecs = map[string]codec{"plain": plain{}, "async": async{}}
var banner = title(codecs["plain"])
var spaces = regexp.MustCompile(`\s+`)

func main() { fmt.Println(banner, title(codecs["async"])) }
