// The price of a pointer's number where the library takes one in a loop that a program would feel: ns for each
// operation. PW_N scales the counts (default 100 = the counts below).
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash/maphash"
	"math/big"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unique"
)

type rec struct {
	ID    int
	Name  string
	Score float64
	Tags  []string
	Live  bool
	A, B  int64
	C     uint32
}

var scale = 100
var check int

func bench(name string, n int, f func()) {
	n = n * scale / 100
	t := time.Now()
	for i := 0; i < n; i++ {
		f()
	}
	d := time.Since(t)
	fmt.Printf("%-52s %9.1f ns\n", name, float64(d.Nanoseconds())/float64(n))
}

func main() {
	if n, err := strconv.Atoi(os.Getenv("PW_N")); err == nil {
		scale = n
	}
	key := make([]byte, 16)
	iv := make([]byte, 16)
	src := make([]byte, 16)
	dst := make([]byte, 64)
	nonce := make([]byte, 12)
	block, _ := aes.NewCipher(key)
	ctr := cipher.NewCTR(block, iv)
	aead, _ := cipher.NewGCM(block)
	cbc := cipher.NewCBCEncrypter(block, iv)
	pool := sync.Pool{New: func() any { return new([64]byte) }}
	r := rec{ID: 7, Name: "name", Score: 1.5, Tags: []string{"a", "b"}, Live: true, A: 1, B: 2, C: 3}
	rv := reflect.ValueOf(&r).Elem()
	seed := maphash.MakeSeed()
	x, y, z := new(big.Int).Lsh(big.NewInt(12345), 200), new(big.Int).Lsh(big.NewInt(54321), 190), new(big.Int)
	ints := make([]int, 8, 64)
	words := []string{"alpha", "beta", "gamma", "delta"}

	bench("strings.Builder: three WriteString and String", 2000000, func() {
		var b strings.Builder
		b.WriteString("one")
		b.WriteString("two")
		b.WriteString("three")
		check += len(b.String())
	})
	bench("slices.Insert of two in the middle, with room", 2000000, func() {
		s := slices.Insert(ints[:8], 4, 1, 2)
		check += len(s)
	})
	bench("slices.Replace of two by three", 2000000, func() {
		s := slices.Replace(ints[:8], 2, 4, 1, 2, 3)
		check += len(s)
	})
	bench("slices.Concat of two", 2000000, func() { check += len(slices.Concat(ints[:4], ints[4:8])) })
	bench("AES-CTR XORKeyStream of 16 bytes", 1000000, func() { ctr.XORKeyStream(dst[:16], src) })
	bench("AES-CBC CryptBlocks of 16 bytes", 1000000, func() { cbc.CryptBlocks(dst[:16], src) })
	bench("AES block Encrypt", 1000000, func() { block.Encrypt(dst[:16], src) })
	bench("AES-GCM Seal of 16 bytes", 300000, func() { check += len(aead.Seal(dst[:0], nonce, src, nil)) })
	bench("sha256.Sum256 of 16 bytes", 1000000, func() { h := sha256.Sum256(src); check += int(h[0]) })
	bench("sync.Pool Get and Put", 3000000, func() {
		p := pool.Get().(*[64]byte)
		pool.Put(p)
	})
	bench("fmt.Sprintf of a number and a string", 1000000, func() { check += len(fmt.Sprintf("%d %s", 7, "x")) })
	bench("json.Marshal of a struct of eight fields", 300000, func() {
		b, _ := json.Marshal(&r)
		check += len(b)
	})
	bench("json.Unmarshal of the same", 100000, func() {
		var o rec
		json.Unmarshal([]byte(`{"ID":7,"Name":"name","Score":1.5,"Tags":["a","b"],"Live":true,"A":1,"B":2,"C":3}`), &o)
		check += o.ID
	})
	bench("reflect: the eight fields of a struct", 1000000, func() {
		for i := 0; i < rv.NumField(); i++ {
			check += int(rv.Field(i).Kind())
		}
	})
	bench("reflect: Set of an int64 field", 2000000, func() { rv.Field(5).SetInt(int64(check)) })
	bench("maphash.String", 2000000, func() { check += int(maphash.String(seed, "a string to hash") & 1) })
	bench("unique.Make of a string", 1000000, func() { check += len(unique.Make("alpha").Value()) })
	bench("sort.Slice of four strings", 500000, func() {
		w := [4]string{words[3], words[1], words[0], words[2]}
		sort.Slice(w[:], func(i, j int) bool { return w[i] < w[j] })
		check += len(w[0])
	})
	bench("big.Int Mul of two four-word numbers", 1000000, func() { check += z.Mul(x, y).BitLen() })
	bench("strings.Join of four", 2000000, func() { check += len(strings.Join(words, ",")) })
	fmt.Println("check", check != 0)
}
