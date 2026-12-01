// wc-like word frequency tool a newcomer would write.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode"
)

const input = `The quick brown fox jumps over the lazy dog.
The dog barks; the fox runs!  Ünïcödé wörds, naïve café.
numbers: 42 3.14 -7 1e3 0x1F 0b101 08

last line without newline`

type kv struct {
	word  string
	count int
}

func main() {
	sc := bufio.NewScanner(strings.NewReader(input))
	lines, words, chars := 0, 0, 0
	freq := map[string]int{}
	for sc.Scan() {
		line := sc.Text()
		lines++
		chars += len([]rune(line)) + 1
		for _, w := range strings.FieldsFunc(line, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '-' }) {
			w = strings.Trim(strings.ToLower(w), ".")
			if w == "" {
				continue
			}
			words++
			freq[w]++
		}
	}
	fmt.Printf("lines=%d words=%d chars=%d\n", lines, words, chars)
	var list []kv
	for w, c := range freq {
		list = append(list, kv{w, c})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].count != list[j].count {
			return list[i].count > list[j].count
		}
		return list[i].word < list[j].word
	})
	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	fmt.Fprintln(tw, "word\tcount\tquoted\t")
	for _, e := range list[:8] {
		fmt.Fprintf(tw, "%s\t%d\t%q\t\n", e.word, e.count, e.word)
	}
	tw.Flush()

	// number parsing as a newcomer would
	for _, s := range []string{"42", "3.14", "-7", "1e3", "0x1F", "0b101", "08", "9223372036854775808", "NaN", "-0", "1_000"} {
		i, ierr := strconv.ParseInt(s, 0, 64)
		f, ferr := strconv.ParseFloat(s, 64)
		fmt.Printf("%-20s int=%d err=%v | float=%g err=%v\n", s, i, ierr, f, ferr)
	}
	fmt.Println(strconv.Quote("tab\there \"q\" ü \x00"), strconv.QuoteToASCII("ü€"), strconv.Itoa(-0))
	fmt.Println(strconv.FormatFloat(1.0/3, 'f', -1, 64), strconv.FormatFloat(1e21, 'g', -1, 64), strconv.FormatFloat(255, 'x', -1, 64))
	v, err := strconv.Atoi(" 12")
	fmt.Println(v, err)
	b, err := strconv.ParseBool("TRUE")
	fmt.Println(b, err)
	u, err := strconv.Unquote(`"é\n"`)
	fmt.Printf("%q %v\n", u, err)

	// strings and bytes helpers
	fmt.Println(strings.Title("hello world"), strings.ToTitle("ǆ"), strings.EqualFold("Straße", "STRASSE"), strings.EqualFold("Gö", "GÖ"))
	fmt.Println(strings.SplitN("a,b,c,d", ",", 2), strings.SplitAfter("a,b,c", ","), strings.Fields("  a \t b\n c  "))
	fmt.Println(strings.Replace("aaaa", "a", "b", 2), strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace("<a>"), strings.Map(func(r rune) rune {
		if r == 'a' {
			return -1
		}
		return unicode.ToUpper(r)
	}, "banana"))
	fmt.Println(strings.Cut("key=value=x", "="))
	fmt.Println(strings.Index("chicken", "ken"), strings.LastIndexAny("golang", "go"), strings.IndexRune("chickén", 'é'), strings.IndexByte("abc", 'c'))
	fmt.Println(strings.Repeat("ab", 3), strings.TrimLeft("xxhixx", "x"), strings.TrimPrefix("prefix-body", "prefix-"), strings.TrimFunc("123abc456", unicode.IsDigit))
	var sb strings.Builder
	for i := 0; i < 3; i++ {
		fmt.Fprintf(&sb, "%d-", i)
	}
	sb.WriteRune('ü')
	fmt.Println(sb.String(), sb.Len())
	fmt.Println(bytes.Compare([]byte("a"), []byte("b")), bytes.ToUpper([]byte("ü")), string(bytes.TrimSpace([]byte("  x  "))), bytes.Contains([]byte("seafood"), []byte("foo")))
	var buf bytes.Buffer
	buf.WriteString("hello ")
	buf.Write([]byte("world"))
	fmt.Fprintf(&buf, " %03d", 7)
	line, err := buf.ReadString(' ')
	fmt.Printf("%q %v %q\n", line, err, buf.String())
	fmt.Printf("%5.2f|%-5d|%+d|%x|%X|%o|%b|%e|%G|%8.3s|%c|%U|%v|%T\n", 3.14159, 42, 5, 255, "hi", 8, 5, 1234.5678, 1e-7, "abcdef", 'λ', 'λ', []byte("ab"), map[string]int{})
	fmt.Printf("%v %+v %#v\n", kv{"a", 1}, kv{"a", 1}, kv{"a", 1})
	fmt.Printf("%08.3f|% d|%x|% x|%#x|%q|%v|%d\n", -3.5, 7, "hi", []byte{1, 2}, 255, []string{"a"}, [2]bool{true}, []int8{-1})
	fmt.Printf("%t %v %p\n", true, nil, nil)
	fmt.Printf("%!d %d\n", "x")
	fmt.Println(fmt.Sprint("a", 1, 2, "b", "c", 3.0, nil), fmt.Sprintln("x", 1))
}
