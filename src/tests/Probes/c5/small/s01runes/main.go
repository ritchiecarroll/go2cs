package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	alphabet  = "abcdefghijklmnopqrstuvwxyz"
	first     = 'a'
	last      = first + rune(len(alphabet)) - 1
	caseDelta = 'a' - 'A'
	shift     = 13
	vowels    = "aeiou"
	mask      = 1<<('e'-'a') | 1<<('i'-'a') | 1
	third     = 1.0 / 3
	ratio     = 2 / 3.0
	limit     = 1e3
	secs      = 60 * 60 * 24
)

const (
	_  = iota
	KB = 1 << (10 * iota)
	MB
)

type Freq [26]int
type Letter rune
type Cipher func(rune) rune

func (l Letter) Upper() Letter  { return l - caseDelta }
func (l Letter) String() string { return "<" + string(rune(l)) + ">" }
func (f *Freq) Add(s string) *Freq {
	for _, r := range strings.ToLower(s) {
		if r >= first && r <= last {
			f[r-first]++
		}
	}
	return f
}
func (f Freq) Top(n int) (out []string) {
	type kv struct {
		r rune
		n int
	}
	var kvs []kv
	for i, c := range f {
		if c > 0 {
			kvs = append(kvs, kv{first + rune(i), c})
		}
	}
	sort.Slice(kvs, func(i, j int) bool { return kvs[i].n > kvs[j].n || kvs[i].n == kvs[j].n && kvs[i].r < kvs[j].r })
	for i := 0; i < n && i < len(kvs); i++ {
		out = append(out, fmt.Sprintf("%c=%d", kvs[i].r, kvs[i].n))
	}
	return
}
func rot(n int) Cipher {
	return func(r rune) rune {
		switch {
		case 'a' <= r && r <= 'z':
			return 'a' + (r-'a'+rune(n)+26)%26
		case r >= 'A' && r <= 'Z':
			return 'A' + (r-'A'+rune(n)+26)%26
		}
		return r
	}
}
func vigenere(s, key string) string {
	b := []byte(s)
	for i, k := 0, 0; i < len(b); i++ {
		if c := b[i]; c >= 'a' && c <= 'z' {
			b[i] = (c-'a'+key[k%len(key)]-'a')%26 + 'a'
			k++
		}
	}
	return string(b)
}
func isPal(s string) bool {
	var rs []rune
	for _, r := range s {
		if unicode.IsLetter(r) {
			rs = append(rs, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(rs)-1; i < j; i, j = i+1, j-1 {
		if rs[i] != rs[j] {
			return false
		}
	}
	return true
}
func reverse(s string) string {
	r := []rune(s)
	for i := range len(r) / 2 {
		r[i], r[len(r)-1-i] = r[len(r)-1-i], r[i]
	}
	return string(r)
}
func title(s string) string {
	prev := ' '
	return strings.Map(func(r rune) rune {
		defer func() { prev = r }()
		if prev == ' ' {
			return unicode.ToTitle(r)
		}
		return r
	}, s)
}
func rle(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] == s[i] {
			j++
		}
		if j-i > 1 {
			fmt.Fprint(&sb, j-i)
		}
		sb.WriteByte(s[i])
		i = j
	}
	return sb.String()
}
func unrle(s string) (string, error) {
	out, n := "", 0
	for i, c := range s {
		if d := c - '0'; d >= 0 && d <= 9 {
			n = n*10 + int(d)
			continue
		}
		out += strings.Repeat(string(c), max(n, 1))
		if n > limit {
			return "", fmt.Errorf("pos %d: %d > %v", i, n, limit)
		}
		n = 0
	}
	return out, nil
}
func parseHex(s string) (v uint32, ok bool) {
	for _, c := range []byte(s) {
		v <<= 4
		switch {
		case '0' <= c && c <= '9':
			v |= uint32(c - '0')
		case 'a' <= c|0x20 && c|0x20 <= 'f':
			v |= uint32(c|0x20-'a') + 10
		default:
			return 0, false
		}
	}
	return v, len(s) > 0
}

func main() {
	next := first + 1
	prev := last - 1
	fmt.Println(next, string(next), prev, last, caseDelta, KB, MB, mask, third, ratio, secs)
	fmt.Printf("%c %q %U %T %v %d\n", next, prev, 'é', caseDelta, third == 1.0/3, KB/3)
	l := Letter('q')
	l++
	fmt.Println(l, l.Upper(), l > 'q', Letter(first+2), []Letter{'x', first}, map[Letter]int{first: 1})
	var f Freq
	f.Add("Hello, World").Add("hey")
	fmt.Println(f.Top(3), f['l'-'a'], f[last-first])
	text := "The Quick Brown Fox, naïve café 日本 🎉!"
	enc := strings.Map(rot(shift), text)
	fmt.Println(enc, strings.Map(rot(-shift), enc) == text, strings.Map(rot(shift), enc) == text)
	fmt.Println(vigenere("attack at dawn", "lemon"), isPal("A man, a plan, a canal: Panama"), isPal("no"), reverse(text))
	fmt.Println(title("hello big wide world"), len(text), utf8.RuneCountInString(text), utf8.RuneLen('🎉'), strings.ToUpper("straße"), strings.EqualFold("Go", "GO"))
	e := rle("aaabccddddd")
	d, err := unrle(e)
	fmt.Println(e, d, err)
	_, err = unrle("2000x")
	fmt.Println(err)
	fmt.Println(parseHex("DeadBeef"))
	fmt.Println(parseHex("xyz"))
	for i, r := range "añ😀\xff!" {
		fmt.Print(i, ":", string(r), "/", r, " ")
	}
	fmt.Println()
	counts := map[bool]int{}
	hist := make(map[rune][]int)
	for i, r := range text {
		counts[strings.ContainsRune(vowels, r)]++
		if unicode.IsUpper(r) {
			hist[r] = append(hist[r], i)
		}
	}
	fmt.Println(counts, hist, len(hist['Z']))
	bits := 0
	for i := first; i <= last; i++ {
		if mask>>(i-first)&1 == 1 {
			bits++
			fmt.Fprintf(os.Stdout, "%c", i)
		}
	}
	fmt.Println(" ", bits)
	words := strings.FieldsFunc("a1b22c;d", func(r rune) bool { return !unicode.IsLetter(r) })
	b := []byte("xyz")
	b[0] ^= ' '
	b = append(b, alphabet[:3]...)
	b = append(b, '!', first, 0x41+1)
	fmt.Println(words, string(b), b[0], alphabet[len(alphabet)-1:], alphabet[3], string(alphabet[3]), "é"[0], []rune("é"))
	pct := 7 * 100 / limit
	half := secs / 2
	fl := float32(third)
	fmt.Println(pct, half, fl, 10/4, 10/4.0, 10.0/4, 7%3, -7/2, -7%3, 1/third, int64(limit)*2, uint8(first)<<1)
	fmt.Printf("%6.2f|%-8s|%+d|%08b|%x|%X|%o|%e|%g|%t|%p\n", third*100, "ab", half, 5, "hi", 255, 8, 12345.678, 1e21, true, nil)
	fmt.Printf("%5t|%v|%+v|%#v|%s|%q|%*d|%[1]v|%%\n", false, []string{"a"}, struct{ A, B int }{1, 2}, []byte{1}, []string{"x", "y"}, 'x', 5, 42)
}
