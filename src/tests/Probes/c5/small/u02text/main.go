// Text tools: a markdown converter, a diff, a word wrapper, a JSON pretty printer, a CSV report and a cipher.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math/bits"
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type blockKind byte

const (
	para blockKind = 'p'
	head blockKind = 'h'
	list blockKind = 'l'
	code blockKind = 'c'
)

type block struct {
	kind  blockKind
	level int
	lines []string
}

var inline = []struct {
	re  *regexp.Regexp
	out string
}{
	{regexp.MustCompile(`\*\*(.+?)\*\*`), "<b>$1</b>"},
	{regexp.MustCompile("`([^`]+)`"), "<code>$1</code>"},
	{regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`), `<a href="$2">$1</a>`},
}

func parse(r io.Reader) (bs []block) {
	sc := bufio.NewScanner(r)
	var cur *block
	inCode := false
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "```") {
			inCode = !inCode
			if inCode {
				bs = append(bs, block{kind: code})
				cur = &bs[len(bs)-1]
			} else {
				cur = nil
			}
			continue
		}
		if inCode {
			cur.lines = append(cur.lines, line)
			continue
		}
		trimmed := strings.TrimSpace(line)
		kind, level := para, 0
		switch {
		case trimmed == "":
			cur = nil
			continue
		case trimmed[0] == '#':
			level = len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
			kind, trimmed = head, strings.TrimSpace(trimmed[level:])
		case strings.HasPrefix(trimmed, "- "), strings.HasPrefix(trimmed, "* "):
			kind, trimmed = list, trimmed[2:]
		}
		if cur == nil || cur.kind != kind || kind == head {
			bs = append(bs, block{kind: kind, level: level})
			cur = &bs[len(bs)-1]
		}
		cur.lines = append(cur.lines, trimmed)
	}
	return
}
func render(w io.Writer, bs []block) (n int, err error) {
	bw := bufio.NewWriter(w)
	defer func() {
		if e := bw.Flush(); err == nil {
			err = e
		}
	}()
	esc := func(s string) string {
		s = html.EscapeString(s)
		for _, r := range inline {
			s = r.re.ReplaceAllString(s, r.out)
		}
		return s
	}
	for _, b := range bs {
		var k int
		switch b.kind {
		case head:
			k, err = fmt.Fprintf(bw, "<h%d>%s</h%[1]d>\n", b.level, esc(b.lines[0]))
		case list:
			k, err = fmt.Fprintf(bw, "<ul>%s</ul>\n", func() (s string) {
				for _, l := range b.lines {
					s += "<li>" + esc(l) + "</li>"
				}
				return
			}())
		case code:
			k, err = fmt.Fprintf(bw, "<pre>%s</pre>\n", html.EscapeString(strings.Join(b.lines, "\n")))
		default:
			k, err = fmt.Fprintf(bw, "<%c>%s</%[1]c>\n", b.kind, esc(strings.Join(b.lines, " ")))
		}
		if n += k; err != nil {
			return
		}
	}
	return
}
func diff(a, b []string) (out []string) {
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	i, j := 0, 0
loop:
	for {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			out = append(out, " "+a[i])
			i, j = i+1, j+1
		case j < len(b) && (i == len(a) || lcs[i][j+1] > lcs[i+1][j]):
			out = append(out, "+"+b[j])
			j++
		case i < len(a):
			out = append(out, "-"+a[i])
			i++
		default:
			break loop
		}
	}
	return
}
func wrap(s string, width int) string {
	var sb strings.Builder
	col := 0
	for i, w := range strings.Fields(s) {
		n := utf8.RuneCountInString(w)
		if i > 0 {
			if col+1+n > width {
				sb.WriteString("\n")
				col = 0
			} else {
				sb.WriteRune(' ')
				col++
			}
		}
		sb.WriteString(w)
		col += n
	}
	return sb.String()
}
func dump(w io.Writer, v any, depth int) {
	pad := strings.Repeat("  ", depth)
	switch v := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(w, "%s%s:", pad, k)
			switch v[k].(type) {
			case map[string]any, []any:
				fmt.Fprintln(w)
				dump(w, v[k], depth+1)
			default:
				dump(w, v[k], 0)
			}
		}
	case []any:
		for _, e := range v {
			fmt.Fprint(w, pad, "-")
			dump(w, e, 0)
		}
	case json.Number:
		if i, err := v.Int64(); err == nil {
			fmt.Fprintf(w, " int %d\n", i)
		} else {
			fmt.Fprintf(w, " num %s\n", v)
		}
	case nil:
		fmt.Fprintln(w, " null")
	default:
		fmt.Fprintf(w, " %T %#v\n", v, v)
	}
}
func vigenere(s, key string, dir int) string {
	i := 0
	return strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII || !unicode.IsLetter(r) {
			return r
		}
		base := 'a'
		if unicode.IsUpper(r) {
			base = 'A'
		}
		k := int(unicode.ToLower(rune(key[i%len(key)])) - 'a')
		i++
		return base + rune((int(r-base)+dir*k+26)%26)
	}, s)
}
func hexdump(b []byte) (s string) {
	for off := 0; off < len(b); off += 16 {
		row := b[off:min(off+16, len(b))]
		s += fmt.Sprintf("%08x  % -48x |%s|\n", off, row, bytes.Map(func(r rune) rune {
			if r < 32 || r > 126 {
				return '.'
			}
			return r
		}, row))
	}
	return
}

type header struct {
	Magic   [4]byte
	Version uint16
	Flags   uint8
	_       uint8
	Size    int32
	Scale   float32
}

const doc = "# Title & more\nHello **bold** and `x < y`\nsecond [link](http://e.x/?a=1&b=2)\n\n- one\n- **two**\n\n```\nif a < b { }\n```\n## Sub\n* z"

func main() {
	bs := parse(strings.NewReader(doc))
	n, err := render(os.Stdout, bs)
	fmt.Println(n, err, len(bs), string(bs[1].kind), bs[0].kind)
	fmt.Printf("%q\n", diff(strings.Split("a b c d e", " "), strings.Split("a x c e f", " ")))
	fmt.Println(wrap("The quick brown fox — jumps över the lazy dög and runs away", 16))
	dec := json.NewDecoder(strings.NewReader(`{"b":[1,2.5,{"z":null}],"a":{"t":true,"s":"q\u00e9\n"},"c":12345678901234567890} {"next":1} x`))
	dec.UseNumber()
	for {
		var v any
		if err := dec.Decode(&v); err != nil {
			fmt.Println(err, err == io.EOF)
			break
		}
		dump(os.Stdout, v, 0)
	}
	enc := vigenere("Attack at Dawn, café!", "Lemon", 1)
	fmt.Println(enc, vigenere(enc, "Lemon", -1))
	cr := csv.NewReader(strings.NewReader("name,qty,price\n\"Nut, big\",3,1.50\nBolt,10,.25\n# c\nBad,x,1\n"))
	cr.Comment = '#'
	recs, err := cr.ReadAll()
	sum := 0.0
	for i, r := range recs[1:] {
		q, e1 := strconv.Atoi(r[1])
		p, e2 := strconv.ParseFloat(r[2], 64)
		if e1 != nil || e2 != nil {
			fmt.Println("row", i+2, e1, e2)
			continue
		}
		sum += float64(q) * p
	}
	fmt.Println(len(recs), err, sum)
	h := header{Magic: [4]byte{'G', 'O', '2', 'C'}, Version: 0x0102, Flags: 1<<7 | 3, Size: -2, Scale: 0.5}
	var buf bytes.Buffer
	fmt.Println(binary.Write(&buf, binary.BigEndian, h), binary.Size(h), buf.Len())
	buf.WriteString("tail\x00é")
	fmt.Print(hexdump(buf.Bytes()))
	var back header
	fmt.Println(binary.Read(&buf, binary.BigEndian, &back), back == h, back, buf.String())
	sumv := sha256.Sum256([]byte("go2cs"))
	fmt.Println(hex.EncodeToString(sumv[:4]), base64.URLEncoding.EncodeToString(sumv[4:9]), bits.OnesCount8(sumv[0]), len(sumv), fmt.Sprintf("%x", sumv) == hex.EncodeToString(sumv[:]))
	fmt.Println(path.Join("a", "../b", "/c"), path.Ext("x.tar.gz"), path.Clean("/a/./b//c/.."), path.Base("/x/y/"))
	freq := map[rune]int{}
	for _, r := range strings.ToLower(doc) {
		if unicode.IsLetter(r) {
			freq[r]++
		}
	}
	type kv struct {
		r rune
		n int
	}
	var kvs []kv
	for r, n := range freq {
		kvs = append(kvs, kv{r, n})
	}
	sort.Slice(kvs, func(i, j int) bool { return kvs[i].n > kvs[j].n || kvs[i].n == kvs[j].n && kvs[i].r < kvs[j].r })
	for _, k := range kvs[:5] {
		fmt.Printf("%c=%d ", k.r, k.n)
	}
	fmt.Println()
	fmt.Println(strings.EqualFold("Straße", "STRASSE"), strings.Title("hello wörld"), strings.ToTitle("ǆ"), strings.Count("cheese", "e"), strings.Count("abc", ""), strings.LastIndexByte("go gopher", 'g'), strings.TrimFunc("123abc456", unicode.IsDigit), strings.SplitAfterN("a,b,c", ",", 2), strings.ContainsAny("x", ""), strings.Replace("aaaa", "a", "b", 2))
	before, after, ok := strings.Cut("key=value=x", "=")
	fmt.Println(before, after, ok, strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace("<a>"), strconv.Quote("tab\t\x01\u2028é"), strconv.QuoteToASCII("é😀"), strconv.FormatInt(-255, 16), strconv.AppendBool([]byte("x"), true))
	_, err = strconv.ParseInt("300", 10, 8)
	_, err2 := strconv.Atoi("12a")
	u, err3 := strconv.ParseUint("0xff", 0, 16)
	fmt.Println(err, err2, u, err3)
	for i, r := range "a\xffé" {
		fmt.Print(i, ":", string(r), " ", utf8.RuneLen(r), " ")
	}
	fmt.Println([]rune("é\xff"), []byte("é"), string([]rune{72, 105, -1}), utf8.ValidString("a\xff"))
	fmt.Printf("|%6.2f|%-8s|%+d|%x|%X|%o|%b|%e|%g|%08.3f|%+q|%U|%c|%t|%p|%5t|%v|\n", 3.14159, "go", 5, "hi", 255, 8, 5, 12345.678, 1e-7, -3.14159, "é", 'é', 0x1F600, true, nil, false, struct {
		A int
		B *int
	}{1, nil})
	fmt.Printf("%[2]d %[1]d %d %!|%z %d\n", 1, 2, 3)
	fmt.Printf("%*d|%-*d|%.*f|%v|%+v|%#v|%T\n", 5, 42, 5, 42, 2, 3.14159, []string{"a"}, h.Magic, []any{1, "a", nil}, map[string][]int{})
	fmt.Printf("%6v|%-6v|%06d|%x|% x|%#x|%s|%v|%q\n", []int{1, 2}, true, -42, []byte("ab"), []byte("ab"), []byte("ab"), []string{"x", "y"}, [2]bool{true}, []string{"x y"})
}
