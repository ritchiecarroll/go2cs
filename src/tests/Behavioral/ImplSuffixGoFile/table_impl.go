package main

import "fmt"

type counts int

const three counts = 3

type ASCII string

type Encoder interface{ Add(k string) }

type enc struct{ out string }

func (e *enc) Add(k string) { e.out += k }

func run() {
	tests := []struct {
		desc string
		f    func(Encoder)
	}{
		{"positional", func(e Encoder) { e.Add("a") }},
		{desc: "named", f: func(e Encoder) { e.Add("b") }},
	}
	for _, tt := range tests {
		e := &enc{}
		tt.f(e)
		fmt.Println(tt.desc, e.out)
	}
}
