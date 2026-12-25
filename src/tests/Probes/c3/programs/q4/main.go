package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"sort"
	"strings"
	"text/template"
	"time"
	"unicode/utf16"
)

type Hash [32]byte
type Block struct {
	Prev Hash
	Data [4]byte
	N    uint32
}

func (b Block) Sum() Hash {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, b)
	return sha256.Sum256(buf.Bytes())
}
func (h Hash) String() string { return hex.EncodeToString(h[:4]) }

type J struct {
	A [2]int            `json:"a"`
	B []byte            `json:"b"`
	C map[string][2]int `json:"c"`
	D [2]*int           `json:"d"`
	E [][2]string       `json:"e"`
}

func reverse(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}

func main() {
	var chain []Block
	prev := Hash{}
	for i := range 3 {
		b := Block{Prev: prev, N: uint32(i)}
		b.Data[i] = byte(i + 1)
		chain = append(chain, b)
		prev = b.Sum()
	}
	for i := 1; i < len(chain); i++ {
		if chain[i].Prev != chain[i-1].Sum() {
			fmt.Println("broken", i)
		}
	}
	fmt.Println("01", chain[1].Prev, chain[2].Prev, prev, chain[0].Data)
	h := md5.Sum([]byte("x"))
	hs := map[[16]byte]string{h: "x"}
	h2 := h
	h2[0] ^= 1
	fmt.Println("02", hs[h], hs[h2] == "", h == md5.Sum([]byte("x")), fmt.Sprintf("%x", h))
	var j J
	err := json.Unmarshal([]byte(`{"a":[1,2,3],"b":"aGk=","c":{"x":[5]},"d":[7,null],"e":[["a","b"],["c"]]}`), &j)
	fmt.Println("03", err, j.A, string(j.B), j.C, *j.D[0], j.D[1] == nil, j.E)
	out, _ := json.Marshal(j)
	fmt.Println("04", string(out))
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, chain[2])
	var rb Block
	err = binary.Read(&buf, binary.BigEndian, &rb)
	fmt.Println("05", err, rb == chain[2], rb.Data)
	a := netip.MustParseAddr("10.0.0.1")
	b4 := a.As4()
	b4[3]++
	fmt.Println("06", a, netip.AddrFrom4(b4), a.Next() == netip.AddrFrom4(b4))
	fmt.Println("07", reverse("héllo, 世界"), utf16.Encode([]rune("a😀")), string(utf16.Decode([]uint16{0x61, 0xd83d, 0xde00, 0xd800})))
	grid := []string{"abc", "def"}
	bs := make([][]byte, len(grid))
	for i := range grid {
		bs[i] = []byte(grid[i])
	}
	bs[0][1] = '#'
	fmt.Println("08", grid, string(bs[0]), string(bytes.Join(bs, []byte{','})))
	cnt := [26]int{}
	for _, c := range "hello" {
		cnt[c-'a']++
	}
	groups := map[[26]int][]string{}
	for _, w := range strings.Fields("eat tea tan ate nat bat") {
		var k [26]int
		for i := range w {
			k[w[i]-'a']++
		}
		groups[k] = append(groups[k], w)
	}
	var gs [][]string
	for _, g := range groups {
		gs = append(gs, g)
	}
	sort.Slice(gs, func(i, j int) bool { return gs[i][0] < gs[j][0] })
	fmt.Println("09", cnt['l'-'a'], gs)
	var sb strings.Builder
	template.Must(template.New("t").Parse(`{{range .}}{{index . 1}};{{end}}`)).Execute(&sb, [][2]int{{1, 2}, {3, 4}})
	fmt.Println("10", sb.String())
	t := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tm := map[time.Time]int{t: 1}
	fmt.Println("11", tm[t.Add(0)], t == t.Add(time.Hour).Add(-time.Hour))
	line := []byte("k1=v1;k2=v2")
	kv := map[string]string{}
	for _, p := range bytes.Split(line, []byte(";")) {
		k, v, _ := bytes.Cut(p, []byte("="))
		kv[string(k)] = string(v)
	}
	line[0], line[3] = 'X', 'Y'
	fmt.Println("12", kv, string(line))
	r := bytes.NewReader([]byte("abcdef"))
	var hdr [2]byte
	var hdrs [][2]byte
	for {
		if _, err := r.Read(hdr[:]); err != nil {
			break
		}
		hdrs = append(hdrs, hdr)
	}
	fmt.Printf("13 %s\n", hdrs)
	c := slices.Collect(slices.Chunk([]int{1, 2, 3, 4, 5}, 2))
	c[0] = append(c[0], 100)
	fmt.Println("14", c, cap(c[1]))
	x := [][2]int{{2, 1}, {1, 9}, {2, 0}}
	slices.SortFunc(x, func(a, b [2]int) int { return slices.Compare(a[:], b[:]) })
	i, ok := slices.BinarySearchFunc(x, [2]int{2, 0}, func(a, b [2]int) int { return slices.Compare(a[:], b[:]) })
	mx := slices.MaxFunc(x, func(a, b [2]int) int { return a[1] - b[1] })
	mx[0] = 50
	fmt.Println("15", x, i, ok, mx)
	hx := make([]byte, 4)
	hex.Decode(hx, []byte("deadbeef"))
	var id [4]byte
	copy(id[:], hx)
	hx[0] = 0
	fmt.Println("16", id, hex.EncodeToString(id[1:3]))
	fmt.Printf("17 %v %x %s %q %d %08b\n", id, id, []byte("ab"), [2]string{"a", "b"}, [2]byte{1, 2}, [1]byte{5})
}
