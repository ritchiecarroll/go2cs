package main

import "fmt"

type item struct{ v any }

func one() {
	type args struct{ a int }
	tests := []struct {
		name string
		in   args
	}{{"x", args{1}}}
	for _, tt := range tests {
		fmt.Println(tt.name, tt.in.a)
	}
}

func two() {
	type args struct{ b string }
	tests := []struct {
		name string
		in   args
	}{{"y", args{"s"}}}
	for _, tt := range tests {
		fmt.Println(tt.name, tt.in.b)
	}
	var x any = struct {
		all []struct {
			name string
			in   args
		}
	}{tests}
	s := x.(struct {
		all []struct {
			name string
			in   args
		}
	})
	fmt.Println(len(s.all))
}

func main() { one(); two() }
