package main

import "fmt"

func anys[S ~[]any](a, b byte) S          { return S{a + b, a << 1, -a, ^a, a >> 1, a &^ b} }
func keys[M ~map[any]any](a, b byte) M    { return M{a << 1: b << 2, a + b: ^a} }
func plainAnys(a, b byte) []any           { return []any{a + b, a << 1, -a, ^a, a >> 1, a &^ b} }
func bytes[S ~[]byte](a, b byte, n int) S { return S{a << n, a<<1 + b, -a, ^a, a * b >> 1} }
func plainBytes(a, b byte, n int) []byte  { return []byte{a << n, a<<1 + b, -a, ^a, a * b >> 1} }

func main() {
	fmt.Printf("%T %v\n", anys[[]any](200, 100)[1], anys[[]any](200, 100))
	fmt.Println(keys[map[any]any](200, 100)[byte(144)], plainAnys(200, 100))
	fmt.Println([]byte(bytes[[]byte](200, 100, 1)), plainBytes(200, 100, 1))
}
