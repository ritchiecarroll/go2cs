package main

import "runtime"

func entry(d any, v ...any) int { _, _, l, _ := runtime.Caller(1); return l }

func table(n string, a ...any) bool {
	print(n)
	for _, x := range a[1:] {
		print(" ", x.(int))
	}
	println()
	return true
}

func one() {
	table("first 21", func(a int) {
		if a == 0 {
			println("x")
		}
	}, entry("one", 1))
	table("second 26", func(a int) {
		if a == 0 {
			println("x")
		}
	}, entry("one", 1))
}

func two() {
	table("two 34 34", func(a int) {
		if a == 0 {
			println("x")
		}
	}, entry("one", 1), entry("two", 2))
}

func main() { one(); two() }
