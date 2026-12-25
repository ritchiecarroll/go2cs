package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"
	"text/template"
	"unicode"
)

type WordCount struct {
	Word  string
	Count int
}
type ByCount []WordCount

func (b ByCount) Len() int      { return len(b) }
func (b ByCount) Swap(i, j int) { b[i], b[j] = b[j], b[i] }
func (b ByCount) Less(i, j int) bool {
	return b[i].Count > b[j].Count || b[i].Count == b[j].Count && b[i].Word < b[j].Word
}

const text = `The quick brown fox. The lazy dog!
the end, the "fox" -- 42 times
héllo wörld`

func caesar(s string, k int) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return 'a' + (r-'a'+rune(k)+26)%26
		case r >= 'A' && r <= 'Z':
			return 'A' + (r-'A'+rune(k)+26)%26
		}
		return r
	}, s)
}
func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
func isPal(s string) bool {
	var out []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c >= 'a' && c <= 'z' {
			out = append(out, c)
		}
	}
	for i := range out {
		if out[i] != out[len(out)-1-i] {
			return false
		}
	}
	return true
}

type rot13 struct{ r io.Reader }

func (r rot13) Read(p []byte) (n int, err error) {
	n, err = r.r.Read(p)
	copy(p[:n], caesar(string(p[:n]), 13))
	return
}

func main() {
	verbose := flag.Bool("v", false, "verbose")
	name := flag.String("name", "world", "who")
	flag.CommandLine.Parse([]string{"-v", "-name=bob", "rest", "more"})
	fmt.Println(*verbose, *name, flag.Args(), flag.NArg())
	counts := make(map[string]int)
	letters := [26]int{}
	sc := bufio.NewScanner(strings.NewReader(text))
	lines := 0
	for sc.Scan() {
		lines++
		for _, w := range strings.FieldsFunc(strings.ToLower(sc.Text()), func(r rune) bool { return !unicode.IsLetter(r) }) {
			counts[w]++
			for _, c := range w {
				if c < 128 {
					letters[c-'a']++
				}
			}
		}
	}
	var wc ByCount
	for w, c := range counts {
		wc = append(wc, WordCount{w, c})
	}
	sort.Sort(wc)
	fmt.Println(lines, wc[:4], len(wc))
	for i, n := range letters {
		if n > 3 {
			fmt.Printf("%c=%d ", 'a'+i, n)
		}
	}
	fmt.Println(caesar("Hello, World", 3), caesar(caesar("abcXYZ", 5), -5), reverse("héllo"), isPal("A man, a plan, a canal: Panama"))
	b, _ := io.ReadAll(rot13{strings.NewReader("Uryyb, Jbeyq!")})
	fmt.Println(string(b))
	re := regexp.MustCompile(`(\w+)@(\w+)\.com`)
	fmt.Println(re.FindAllString("bob@example.com, al@test.com", -1), re.FindStringSubmatch("x bob@example.com"), re.ReplaceAllString("bob@example.com", "$2:$1"))
	r := csv.NewReader(strings.NewReader("name,age\n\"Smith, J\",42\nAl,7\n"))
	recs, err := r.ReadAll()
	fmt.Println(recs, len(recs), err)
	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	fmt.Fprintln(tw, "a\tbbb\tc")
	fmt.Fprintln(tw, "aaaa\tb\tccccc")
	tw.Flush()
	tm := template.Must(template.New("t").Funcs(template.FuncMap{"up": strings.ToUpper}).Parse("{{range $i, $w := .Words}}{{if $i}}, {{end}}{{$w.Word | up}}={{printf \"%03d\" $w.Count}}{{else}}none{{end}} {{len .Words}} {{.Name}}\n"))
	if err := tm.Execute(os.Stdout, map[string]any{"Words": wc[:2], "Name": "N"}); err != nil {
		fmt.Println(err)
	}
	dir, err := os.MkdirTemp("", "x")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	fn := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(fn, []byte("one\ntwo\r\nthree"), 0o644); err != nil {
		panic(err)
	}
	f, _ := os.OpenFile(fn, os.O_APPEND|os.O_WRONLY, 0)
	fmt.Fprintf(f, "\nfour %d", 4)
	f.Close()
	data, err := os.ReadFile(fn)
	fmt.Printf("%q %v\n", data, err)
	rd := bufio.NewReader(bytes.NewReader(data))
	for {
		line, err := rd.ReadString('\n')
		fmt.Printf("[%s] ", strings.TrimSpace(line))
		if err == io.EOF {
			break
		}
	}
	st, _ := os.Stat(fn)
	fmt.Println(st.Size(), st.Name(), st.IsDir(), st.Mode(), filepath.Ext(fn), filepath.Base(dir) != "")
	var a, c int
	var s string
	n, err := fmt.Sscanf("10-abc 7", "%d-%s %d", &a, &s, &c)
	fmt.Println(n, err, a, s, c)
	n, err = fmt.Sscan("3 x", &a, &c)
	fmt.Println(n, err, a)
	var buf bytes.Buffer
	buf.WriteString("abc")
	buf.Write([]byte{'d', 10})
	fmt.Print(buf.String(), buf.Len(), "\n")
	fmt.Println(strings.Replace("aaa", "a", "b", 2), strings.TrimLeft("xxabc", "x"), strings.Index("chicken", "ken"), strings.EqualFold("Go", "GO"), strings.Join([]string{"a", "b"}, "-"), strings.TrimSuffix("a.go", ".go"), strings.SplitN("a:b:c", ":", 2), strings.Count("cheese", "e"), strings.LastIndex("go gopher", "go"))
	before, after, found := strings.Cut("key=value=x", "=")
	fmt.Println(before, after, found, strings.ContainsAny("abc", "xyzc"), strings.HasPrefix("golang", "go"))
	for i := 0; i < 5; i++ {
		fmt.Print(string(rune('a'+i)), string("xyz"[i%3]), " ")
	}
	fmt.Println()
}
