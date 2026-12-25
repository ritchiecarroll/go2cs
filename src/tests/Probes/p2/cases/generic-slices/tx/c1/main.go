package main

import "fmt"

type uidx uint32

func swap_int64[S ~[]E, E any](s S, i, j int64)      { s[int(i)], s[int(j)] = s[int(j)], s[int(i)] }
func set_int64[S ~[]E, E any](s S, i int64, e E)     { s[int(i)] = e }
func cut_int64[S ~[]E, E any](s S, i, j int64) S     { return s[int(i):int(j)] }
func swap_uint[S ~[]E, E any](s S, i, j uint)        { s[int(i)], s[int(j)] = s[int(j)], s[int(i)] }
func set_uint[S ~[]E, E any](s S, i uint, e E)       { s[int(i)] = e }
func cut_uint[S ~[]E, E any](s S, i, j uint) S       { return s[int(i):int(j)] }
func swap_uint32[S ~[]E, E any](s S, i, j uint32)    { s[int(i)], s[int(j)] = s[int(j)], s[int(i)] }
func set_uint32[S ~[]E, E any](s S, i uint32, e E)   { s[int(i)] = e }
func cut_uint32[S ~[]E, E any](s S, i, j uint32) S   { return s[int(i):int(j)] }
func swap_uint64[S ~[]E, E any](s S, i, j uint64)    { s[int(i)], s[int(j)] = s[int(j)], s[int(i)] }
func set_uint64[S ~[]E, E any](s S, i uint64, e E)   { s[int(i)] = e }
func cut_uint64[S ~[]E, E any](s S, i, j uint64) S   { return s[int(i):int(j)] }
func swap_uintptr[S ~[]E, E any](s S, i, j uintptr)  { s[int(i)], s[int(j)] = s[int(j)], s[int(i)] }
func set_uintptr[S ~[]E, E any](s S, i uintptr, e E) { s[int(i)] = e }
func cut_uintptr[S ~[]E, E any](s S, i, j uintptr) S { return s[int(i):int(j)] }
func swap_uidx[S ~[]E, E any](s S, i, j uidx)        { s[int(i)], s[int(j)] = s[int(j)], s[int(i)] }
func set_uidx[S ~[]E, E any](s S, i uidx, e E)       { s[int(i)] = e }
func cut_uidx[S ~[]E, E any](s S, i, j uidx) S       { return s[int(i):int(j)] }

type my []int

func main() {
	var x my
	x = my{1, 2, 3}
	set_int64(x, int64(1), 5)
	swap_int64(x, int64(0), int64(2))
	fmt.Println(x, cut_int64(x, int64(1), int64(2)))
	x = my{1, 2, 3}
	set_uint(x, uint(1), 5)
	swap_uint(x, uint(0), uint(2))
	fmt.Println(x, cut_uint(x, uint(1), uint(2)))
	x = my{1, 2, 3}
	set_uint32(x, uint32(1), 5)
	swap_uint32(x, uint32(0), uint32(2))
	fmt.Println(x, cut_uint32(x, uint32(1), uint32(2)))
	x = my{1, 2, 3}
	set_uint64(x, uint64(1), 5)
	swap_uint64(x, uint64(0), uint64(2))
	fmt.Println(x, cut_uint64(x, uint64(1), uint64(2)))
	x = my{1, 2, 3}
	set_uintptr(x, uintptr(1), 5)
	swap_uintptr(x, uintptr(0), uintptr(2))
	fmt.Println(x, cut_uintptr(x, uintptr(1), uintptr(2)))
	x = my{1, 2, 3}
	set_uidx(x, uidx(1), 5)
	swap_uidx(x, uidx(0), uidx(2))
	fmt.Println(x, cut_uidx(x, uidx(1), uidx(2)))
}
