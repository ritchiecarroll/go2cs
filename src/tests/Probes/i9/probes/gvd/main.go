package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"
	"unsafe"
)

type P struct{ X, Y int32 }
type Buf []byte

func (b Buf) Len() int       { return len(b) }
func (b *Buf) Trim()         { *b = (*b)[1:] }
func first[S ~[]E, E any](s S) E { return s[0] }
func vari(b ...byte) int     { b[0] = 'V'; return len(b) }

type T struct {
	name string
	f    func() string
}

func held() (*uint64, []byte) {
	k := new(uint64)
	*k = 0x6867666564636261
	return k, unsafe.Slice((*byte)(unsafe.Pointer(k)), 8)
}

var uses = []T{
	{"defined type", func() string { k, b := held(); d := Buf(b); d.Trim(); d[0] = 'z'; return fmt.Sprintf("%d %s %x", d.Len(), d, *k) }},
	{"interface", func() string { _, b := held(); var i any = b; c, ok := i.([]byte); return fmt.Sprint(string(c), ok) }},
	{"variadic", func() string { k, b := held(); return fmt.Sprint(vari(b...), *k&0xff) }},
	{"generic", func() string { _, b := held(); return fmt.Sprint(first(b), first(Buf(b)), slices.Max(b), slices.Contains(b, 'c'), len(slices.Grow(b, 20))) }},
	{"append spread", func() string { _, b := held(); return string(append([]byte("x"), b[2:]...)) + string(append([]byte(nil), b...)) }},
	{"insert delete", func() string { _, b := held(); return string(slices.Insert(b, 1, 'Q')) + string(slices.Delete(b, 0, 2)) }},
	{"map key", func() string { _, b := held(); m := map[string]int{"abcdefgh": 3}; return fmt.Sprint(m[string(b)]) }},
	{"switch string", func() string { _, b := held(); switch string(b[:2]) { case "ab": return "yes" }; return "no" }},
	{"sha256", func() string { _, b := held(); return fmt.Sprintf("%x", sha256.Sum256(b))[:16] }},
	{"crc32", func() string { _, b := held(); return fmt.Sprint(crc32.ChecksumIEEE(b), crc32.Checksum(b, crc32.MakeTable(crc32.Castagnoli))) }},
	{"base64", func() string { _, b := held(); d := make([]byte, 12); base64.StdEncoding.Encode(d, b); return string(d) + hex.EncodeToString(b) }},
	{"decode into", func() string { k, b := held(); hex.Decode(b, []byte("0102030405060708")); return fmt.Sprintf("%x", *k) }},
	{"json", func() string { _, b := held(); j, e := json.Marshal(b); r, e2 := json.Marshal(json.RawMessage(`"q"`)); return fmt.Sprint(string(j), e, string(r), e2) }},
	{"readfull", func() string { k, b := held(); n, e := io.ReadFull(strings.NewReader("ABCDEFGHIJ"), b); return fmt.Sprintf("%d %v %x", n, e, *k) }},
	{"bufio", func() string { _, b := held(); s, _ := bufio.NewReader(bytes.NewReader(b)).ReadString('c'); var bb bytes.Buffer; bb.Write(b); return s + bb.String() }},
	{"bytes.NewBuffer", func() string { k, b := held(); w := bytes.NewBuffer(b[:0]); w.WriteString("xyz"); w.WriteByte('!'); return fmt.Sprintf("%s %x", w, *k) }},
	{"strconv append", func() string { k, b := held(); c := strconv.AppendInt(b[:0], 77, 10); return fmt.Sprintf("%s %x", c, *k) }},
	{"utf8", func() string { _, b := held(); r, n := utf8.DecodeRune(b); utf8.EncodeRune(b, 'é'); return fmt.Sprint(r, n, utf8.Valid(b), utf8.RuneCount(b)) }},
	{"regexp", func() string { _, b := held(); return string(regexp.MustCompile("c.e").Find(b)) }},
	{"reflect copy", func() string { k, b := held(); n := reflect.Copy(reflect.ValueOf(b), reflect.ValueOf([]byte("RR"))); return fmt.Sprint(n, *k&0xffff, reflect.Append(reflect.ValueOf(b), reflect.ValueOf(byte(1))).Len(), reflect.ValueOf(b).Slice(1, 3).Len()) }},
	{"binary write read", func() string { _, b := held(); var bb bytes.Buffer; binary.Write(&bb, binary.LittleEndian, b); var p P; binary.Read(bytes.NewReader(b), binary.LittleEndian, &p); return fmt.Sprint(bb.Len(), p) }},
	{"three index", func() string { _, b := held(); c := b[1:3:4]; c = append(c, 'N'); c = append(c, 'M'); return fmt.Sprint(string(b), string(c), cap(b[2:])) }},
	{"SliceData", func() string { k, b := held(); *unsafe.SliceData(b) = 'S'; s := unsafe.String(unsafe.SliceData(b), len(b)); return fmt.Sprintf("%s %x", s, *k&0xff) }},
	{"array through element", func() string { _, b := held(); p := (*[4]byte)(unsafe.Pointer(&b[2])); p[0] = '9'; return string(b) }},
	{"copy into array", func() string { _, b := held(); var a [8]byte; copy(a[:], b); copy(b, a[4:]); return string(a[:]) + string(b) }},
	{"struct elements", func() string { b := make([]byte, 16); v := unsafe.Slice((*P)(unsafe.Pointer(&b[0])), 2); v[1].Y = 5; w := append(v[:1:1], P{1, 2}); s := slices.Clone(v); return fmt.Sprint(v, w, s, b[12], len(append([]P{{9, 9}}, v...))) }},
	{"struct array ptr", func() string { p := [4]P{}; v := unsafe.Slice((*uint64)(unsafe.Pointer(&p)), 4); v[3] = 1; q := (*[4]P)(unsafe.Pointer(&v[0])); return fmt.Sprint(p, q[3]) }},
	{"atomic element", func() string { var a [2]uint64; v := unsafe.Slice((*uint32)(unsafe.Pointer(&a)), 4); atomic.AddUint32(&v[2], 7); return fmt.Sprint(a, atomic.LoadUint32(&v[2])) }},
	{"file", func() string {
		_, b := held()
		r, w, e := os.Pipe()
		if e != nil {
			return "no pipe"
		}
		n, e := w.Write(b)
		w.Close()
		m, e2 := r.Read(b[4:])
		return fmt.Sprint(n, e, m, e2, string(b))
	}},
	{"compare nil", func() string { _, b := held(); return fmt.Sprint(b == nil, len(b[8:]), b[8:] == nil, bytes.Compare(b, nil)) }},
	{"string bytes", func() string { s := strings.Repeat("ab", 4); b := unsafe.Slice(unsafe.StringData(s), len(s)); h := sha256.Sum256(b); a := [4]byte(b); return fmt.Sprintf("%x %s %s", h[:4], a, bytes.ToUpper(b)) }},
	{"string bytes ptr", func() string { s := strings.Repeat("ab", 4); b := unsafe.Slice(unsafe.StringData(s), len(s)); p := (*[4]byte)(b); return string(p[:]) }},
}

func fresh(f func(b []byte) int) func() string {
	return func() string { return fmt.Sprint(f(make([]byte, 8))) }
}

var ends = []T{
	{"uint16 at 7 n1", fresh(func(b []byte) int { return len(unsafe.Slice((*uint16)(unsafe.Pointer(&b[7])), 1)) })},
	{"uint16 at 7 n2", fresh(func(b []byte) int { return len(unsafe.Slice((*uint16)(unsafe.Pointer(&b[7])), 2)) })},
	{"uint16 at 0 n5", fresh(func(b []byte) int { return len(unsafe.Slice((*uint16)(unsafe.Pointer(&b[0])), 5)) })},
	{"uint64 at 0 n9", fresh(func(b []byte) int { return len(unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), 9)) })},
	{"uint16 at 7, number taken", fresh(func(b []byte) int { p := &b[7]; u := uintptr(unsafe.Pointer(p)); n := len(unsafe.Slice((*uint16)(unsafe.Pointer(&b[7])), 1)); if u == 0 || *p != 0 { n = 9 }; return n })},
	{"P at 0 n2", fresh(func(b []byte) int { return len(unsafe.Slice((*P)(unsafe.Pointer(&b[0])), 2)) })},
	{"byte of P n17", func() string { p := make([]P, 2); return fmt.Sprint(len(unsafe.Slice((*byte)(unsafe.Pointer(&p[0])), 17))) }},
	{"int32 of P n5", func() string { p := make([]P, 2); return fmt.Sprint(len(unsafe.Slice((*int32)(unsafe.Pointer(&p[0])), 5))) }},
	{"byte of uint32s n9", func() string { p := make([]uint32, 2); return fmt.Sprint(len(unsafe.Slice((*byte)(unsafe.Pointer(&p[0])), 9))) }},
	{"byte of array elem n9", func() string { p := new([2]uint32); return fmt.Sprint(len(unsafe.Slice((*byte)(unsafe.Pointer(&p[0])), 9))) }},
	{"byte of array n9", func() string { p := new([2]uint32); return fmt.Sprint(len(unsafe.Slice((*byte)(unsafe.Pointer(p)), 9))) }},
	{"int8 at 0 n9", fresh(func(b []byte) int { return len(unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), 9)) })},
	{"byte of var n9", func() string { p := new(uint64); return fmt.Sprint(len(unsafe.Slice((*byte)(unsafe.Pointer(p)), 9))) }},
	{"store past the end", func() string { b := make([]byte, 8); v := unsafe.Slice((*uint16)(unsafe.Pointer(&b[0])), 5); _ = v[4]; return "served" }},
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if len(s) > 70 {
				s = s[:70]
			}
			fmt.Println("panic: " + s)
		}
	}()
	for _, t := range append(uses, ends...) {
		if len(os.Args) < 2 {
			fmt.Println(t.name)
		} else if t.name == os.Args[1] {
			fmt.Println(t.f())
		}
	}
}
