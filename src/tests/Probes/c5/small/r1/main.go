package main

import "fmt"

func id[T any](v T) T { return v }

type num interface{ ~int | ~string }
type structPtr[T any] interface{ *T }
type pair struct {
	A [2]int
	N int
}
type hasArr interface{ pair | int }

// two type parameters in two orders, by value and by address
func kv[K num, V any](k K, v V, mutate func(*V)) {
	p := id(struct {
		A K
		B V
	}{k, v})
	d := id(p)
	mutate(&d.B)
	fmt.Println(p.A, p.B, d.B)
}
func vk[V any, K num](k K, v V, mutate func(*V)) {
	p := id(struct {
		A K
		B V
	}{k, v})
	d := id(p)
	mutate(&d.B)
	fmt.Println(p.A, p.B, d.B)
}
func kvp[K num, V any](k K, v V, mutate func(*V)) {
	p := id(&struct {
		C K
		D V
	}{k, v})
	d := *p
	mutate(&d.D)
	fmt.Println(p.C, p.D, d.D)
}
func vkp[V any, K num](k K, v V, mutate func(*V)) {
	p := id(&struct {
		C K
		D V
	}{k, v})
	d := *p
	mutate(&d.D)
	fmt.Println(p.C, p.D, d.D)
}
func main() {
	m := func(x *[2]int) { x[0] = 9 }
	kv("k", [2]int{1, 2}, m)
	vk("k", [2]int{1, 2}, m)
	kvp(7, [2]int{1, 2}, m)
	vkp(7, [2]int{1, 2}, m)
	kv(1, 2, func(x *int) { *x++ })
	vk(1, 2, func(x *int) { *x++ })
	vkp(3, 4, func(x *int) { *x++ })
}
