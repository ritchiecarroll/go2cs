package main

import "fmt"

type idx int
type uidx uint32

func get_int[S ~[]E, E any](s S, i int) E            { return s[i] }
func set_int[S ~[]E, E any](s S, i int, e E)         { s[i] = e }
func cut_int[S ~[]E, E any](s S, i int) S            { return s[i:] }
func get_int8[S ~[]E, E any](s S, i int8) E          { return s[i] }
func set_int8[S ~[]E, E any](s S, i int8, e E)       { s[i] = e }
func cut_int8[S ~[]E, E any](s S, i int8) S          { return s[i:] }
func get_int16[S ~[]E, E any](s S, i int16) E        { return s[i] }
func set_int16[S ~[]E, E any](s S, i int16, e E)     { s[i] = e }
func cut_int16[S ~[]E, E any](s S, i int16) S        { return s[i:] }
func get_int32[S ~[]E, E any](s S, i int32) E        { return s[i] }
func set_int32[S ~[]E, E any](s S, i int32, e E)     { s[i] = e }
func cut_int32[S ~[]E, E any](s S, i int32) S        { return s[i:] }
func get_int64[S ~[]E, E any](s S, i int64) E        { return s[i] }
func set_int64[S ~[]E, E any](s S, i int64, e E)     { s[i] = e }
func cut_int64[S ~[]E, E any](s S, i int64) S        { return s[i:] }
func get_uint[S ~[]E, E any](s S, i uint) E          { return s[i] }
func set_uint[S ~[]E, E any](s S, i uint, e E)       { s[i] = e }
func cut_uint[S ~[]E, E any](s S, i uint) S          { return s[i:] }
func get_uint8[S ~[]E, E any](s S, i uint8) E        { return s[i] }
func set_uint8[S ~[]E, E any](s S, i uint8, e E)     { s[i] = e }
func cut_uint8[S ~[]E, E any](s S, i uint8) S        { return s[i:] }
func get_uint16[S ~[]E, E any](s S, i uint16) E      { return s[i] }
func set_uint16[S ~[]E, E any](s S, i uint16, e E)   { s[i] = e }
func cut_uint16[S ~[]E, E any](s S, i uint16) S      { return s[i:] }
func get_uint32[S ~[]E, E any](s S, i uint32) E      { return s[i] }
func set_uint32[S ~[]E, E any](s S, i uint32, e E)   { s[i] = e }
func cut_uint32[S ~[]E, E any](s S, i uint32) S      { return s[i:] }
func get_uint64[S ~[]E, E any](s S, i uint64) E      { return s[i] }
func set_uint64[S ~[]E, E any](s S, i uint64, e E)   { s[i] = e }
func cut_uint64[S ~[]E, E any](s S, i uint64) S      { return s[i:] }
func get_uintptr[S ~[]E, E any](s S, i uintptr) E    { return s[i] }
func set_uintptr[S ~[]E, E any](s S, i uintptr, e E) { s[i] = e }
func cut_uintptr[S ~[]E, E any](s S, i uintptr) S    { return s[i:] }
func get_idx[S ~[]E, E any](s S, i idx) E            { return s[i] }
func set_idx[S ~[]E, E any](s S, i idx, e E)         { s[i] = e }
func cut_idx[S ~[]E, E any](s S, i idx) S            { return s[i:] }
func get_uidx[S ~[]E, E any](s S, i uidx) E          { return s[i] }
func set_uidx[S ~[]E, E any](s S, i uidx, e E)       { s[i] = e }
func cut_uidx[S ~[]E, E any](s S, i uidx) S          { return s[i:] }
func put[S ~[]E, E any](d map[string][]E, s S)       { d["a"] = s }
func ret[S ~[]E, E any](s S) []E                     { return s }
func asg[S ~[]E, E any](s S) []E                     { var v []E = s; return v }

type box[E any] struct{ v []E }

func fld[S ~[]E, E any](s S) []E          { var b box[E]; b.v = s; return b.v }
func pass[S ~[]E, E any](s S) int         { return cnt[E](s) }
func cnt[E any](s []E) int                { return len(s) }
func lits[S ~[]E, E any](s S) [][]E       { return [][]E{s} }
func mapl[S ~[]E, E any](s S) map[int][]E { return map[int][]E{1: s} }
func litv[S ~[]E, E any](s S) box[E]      { return box[E]{v: s} }
func anon[S ~[]E, E any](s S) int         { return len(struct{ v []E }{s}.v) }

func main() {
	x := []int{1, 2, 3}
	set_int(x, int(1), 5)
	fmt.Println(get_int(x, int(1)), len(cut_int(x, int(1))))
	set_int8(x, int8(1), 5)
	fmt.Println(get_int8(x, int8(1)), len(cut_int8(x, int8(1))))
	set_int16(x, int16(1), 5)
	fmt.Println(get_int16(x, int16(1)), len(cut_int16(x, int16(1))))
	set_int32(x, int32(1), 5)
	fmt.Println(get_int32(x, int32(1)), len(cut_int32(x, int32(1))))
	set_int64(x, int64(1), 5)
	fmt.Println(get_int64(x, int64(1)), len(cut_int64(x, int64(1))))
	set_uint(x, uint(1), 5)
	fmt.Println(get_uint(x, uint(1)), len(cut_uint(x, uint(1))))
	set_uint8(x, uint8(1), 5)
	fmt.Println(get_uint8(x, uint8(1)), len(cut_uint8(x, uint8(1))))
	set_uint16(x, uint16(1), 5)
	fmt.Println(get_uint16(x, uint16(1)), len(cut_uint16(x, uint16(1))))
	set_uint32(x, uint32(1), 5)
	fmt.Println(get_uint32(x, uint32(1)), len(cut_uint32(x, uint32(1))))
	set_uint64(x, uint64(1), 5)
	fmt.Println(get_uint64(x, uint64(1)), len(cut_uint64(x, uint64(1))))
	set_uintptr(x, uintptr(1), 5)
	fmt.Println(get_uintptr(x, uintptr(1)), len(cut_uintptr(x, uintptr(1))))
	set_idx(x, idx(1), 5)
	fmt.Println(get_idx(x, idx(1)), len(cut_idx(x, idx(1))))
	set_uidx(x, uidx(1), 5)
	fmt.Println(get_uidx(x, uidx(1)), len(cut_uidx(x, uidx(1))))
	d := map[string][]int{}
	put(d, x)
	fmt.Println(d, ret(x), asg(x), fld(x), pass(x), lits(x), mapl(x), litv(x), anon(x))
}
