package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"hash/fnv"
	"html"
	"io"
	"math/rand"
	randv2 "math/rand/v2"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode/utf16"
)

type Shape interface{ Area() float64 }
type Sq struct{ S float64 }
type Ci struct{ R float64 }

func (s Sq) Area() float64  { return s.S * s.S }
func (c *Ci) Area() float64 { return 3 * c.R * c.R }

type Doc struct {
	N  string
	L  []Shape
	M  map[string][]int
	P  *Doc
	U  uint8
	F  float32
	T  [3]string
	un int
}
type Animal struct {
	Kind string          `json:"kind"`
	Data json.RawMessage `json:"data"`
}
type Temp struct{ C float64 }

func (t Temp) MarshalJSON() ([]byte, error) { return fmt.Appendf(nil, `"%.1fC"`, t.C), nil }
func (t *Temp) UnmarshalJSON(b []byte) error {
	_, err := fmt.Sscanf(string(b), `"%fC"`, &t.C)
	return err
}

func main() {
	r := rand.New(rand.NewSource(42))
	fmt.Println(r.Intn(100), r.Intn(100), r.Float64(), r.Perm(5), r.Int63(), r.NormFloat64(), r.Uint32(), r.Int31n(10), r.ExpFloat64())
	r2 := randv2.New(randv2.NewPCG(1, 2))
	fmt.Println(r2.IntN(100), r2.Uint64(), r2.Float64(), r2.Perm(4), r2.Int32N(9), r2.NormFloat64())
	s := []int{1, 2, 3, 4, 5}
	r.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
	fmt.Println(s, randv2.New(randv2.NewChaCha8([32]byte{1})).Uint64())
	fmt.Printf("%x\n%x\n", sha256.Sum256([]byte("abc")), md5.Sum(nil))
	h := hmac.New(sha256.New, []byte("k"))
	h.Write([]byte("m"))
	f := fnv.New64a()
	f.Write([]byte("hello"))
	fmt.Printf("%x %x %x\n", h.Sum(nil), f.Sum64(), crc32.ChecksumIEEE([]byte("hello")))
	gob.Register(Sq{})
	gob.Register(&Ci{})
	var b bytes.Buffer
	d := Doc{"n", []Shape{Sq{2}, &Ci{1}}, map[string][]int{"a": {1, 2}}, &Doc{N: "in"}, 200, 1.5, [3]string{"x"}, 5}
	fmt.Println(gob.NewEncoder(&b).Encode(d))
	var d2 Doc
	fmt.Println(gob.NewDecoder(&b).Decode(&d2), d2.N, d2.L[0], d2.L[1].Area(), d2.M, d2.P.N, d2.U, d2.F, d2.T, d2.un)
	var z bytes.Buffer
	gw := gzip.NewWriter(&z)
	gw.Write([]byte(strings.Repeat("abc", 1000)))
	gw.Close()
	gr, err := gzip.NewReader(&z)
	fmt.Println(z.Len() < 100, err)
	out, err := io.ReadAll(gr)
	fmt.Println(len(out), err)
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create("a.txt")
	io.WriteString(w, "zipped")
	zw.Close()
	zr, err := zip.NewReader(bytes.NewReader(zb.Bytes()), int64(zb.Len()))
	rc, _ := zr.File[0].Open()
	out, _ = io.ReadAll(rc)
	fmt.Println(zr.File[0].Name, string(out), err)
	dec := json.NewDecoder(strings.NewReader(`{"kind":"a","data":{"x":1}} {"kind":"b","data":[1,2]} {"kind":3}`))
	for {
		var a Animal
		if err := dec.Decode(&a); err != nil {
			fmt.Println(err)
			break
		}
		var v any
		json.Unmarshal(a.Data, &v)
		fmt.Printf("%s %v %T\n", a.Kind, v, v)
	}
	dd := json.NewDecoder(strings.NewReader(`{"C":1,"X":2}`))
	dd.DisallowUnknownFields()
	var dst struct{ C int }
	fmt.Println(dd.Decode(&dst), dst)
	un := json.NewDecoder(strings.NewReader(`{"a":12345678901234567890,"b":[1.0,1e3,null,true]}`))
	un.UseNumber()
	var any1 any
	fmt.Println(un.Decode(&any1), any1)
	bs, err := json.Marshal(map[string]any{"t": Temp{36.6}, "p": &Temp{1}, "n": nil, "f": 1e21, "g": 1e-7, "i": int64(1 << 60), "u": "é<\x01"})
	fmt.Println(string(bs), err)
	var tm map[string]Temp
	fmt.Println(json.Unmarshal([]byte(`{"a":"12.5C"}`), &tm), tm)
	_, err = json.Marshal(map[string]any{"c": make(chan int)})
	fmt.Println(err)
	fmt.Println(json.Unmarshal([]byte(`{}`), tm), json.Unmarshal([]byte(`1`), nil), json.Valid([]byte(`{"a":}`)))
	var ind bytes.Buffer
	json.Indent(&ind, []byte(`{"a":[1,2],"b":{}}`), "", "  ")
	fmt.Println(ind.String())
	fmt.Println(html.EscapeString("<a&'\">"), html.UnescapeString("&lt;&eacute;&#39;"), path.Join("a", "../b", "/c"), filepath.Ext("x.tar.gz"), path.Base("/a/b/"), path.Clean("a//b/./../c"), utf16.Encode([]rune("a😀")))
	fmt.Println(filepath.Match("*.go", "a.go"))
	type P struct {
		N string
		A int
	}
	ps := make([]P, 0)
	for i := range 30 {
		ps = append(ps, P{fmt.Sprint(i), i * 7 % 5})
	}
	q := slices.Clone(ps)
	sort.Slice(ps, func(i, j int) bool { return ps[i].A < ps[j].A })
	slices.SortFunc(q, func(a, b P) int { return a.A - b.A })
	fmt.Println(ps)
	fmt.Println(q)
}
