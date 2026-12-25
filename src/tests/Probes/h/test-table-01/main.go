package main

import "fmt"

type Encoder interface{ AddBool(k string, v bool) }

type enc struct{ out string }

func (e *enc) AddBool(k string, v bool) { e.out = fmt.Sprintf("%q:%v", k, v) }

func run() {
	tests := []struct {
		desc     string
		expected string
		f        func(Encoder)
	}{
		{"bool", `"k":true`, func(e Encoder) { e.AddBool("k", true) }},
		{
			desc:     "named",
			expected: `"k":false`,
			f:        func(e Encoder) { e.AddBool("k", false) },
		},
	}
	for _, tt := range tests {
		e := &enc{}
		tt.f(e)
		fmt.Println(tt.desc, e.out == tt.expected)
	}
}

func main() { run() }
