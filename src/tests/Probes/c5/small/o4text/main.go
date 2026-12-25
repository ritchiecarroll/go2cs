package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"
	"unicode"
)

type wordCount struct {
	Word string
	N    int
}

func count(r io.Reader) (out []wordCount, total int, err error) {
	defer func() { fmt.Printf("counted %d of %d, %v\n", len(out), total, err) }()
	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanWords)
	m := map[string]*wordCount{}
	for sc.Scan() {
		w := strings.ToLower(strings.TrimFunc(sc.Text(), func(r rune) bool { return !unicode.IsLetter(r) }))
		if w == "" {
			continue
		}
		total++
		if c, ok := m[w]; ok {
			c.N++
		} else {
			m[w] = &wordCount{w, 1}
		}
	}
	for _, c := range m {
		out = append(out, *c)
	}
	slices.SortFunc(out, func(a, b wordCount) int {
		if a.N != b.N {
			return b.N - a.N
		}
		return strings.Compare(a.Word, b.Word)
	})
	return out[:min(4, len(out))], total, sc.Err()
}

type Item struct {
	XMLName xml.Name  `xml:"item"`
	ID      int       `xml:"id,attr"`
	Title   string    `xml:"title"`
	Tags    []string  `xml:"tags>tag"`
	When    time.Time `xml:"when"`
	Note    *string   `xml:"note,omitempty"`
}

type upper struct{ w io.Writer }

func (u upper) Write(p []byte) (int, error) { return u.w.Write(bytes.ToUpper(p)) }

func roundtrip(s string) (string, int, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := io.WriteString(zw, s); err != nil {
		return "", 0, err
	}
	if err := zw.Close(); err != nil {
		return "", 0, err
	}
	n := buf.Len()
	zr, err := gzip.NewReader(&buf)
	if err != nil {
		return "", n, err
	}
	defer zr.Close()
	b, err := io.ReadAll(zr)
	return string(b), n, err
}

const page = `{{define "row"}}{{.Word | printf "%-6s"}} {{repeat "*" .N}}{{end -}}
{{range .}}{{template "row" .}}
{{else}}none
{{end}}`

func main() {
	text := "The cat and the dog. The end, and THE cat's hat — naïve café!"
	top, total, err := count(strings.NewReader(text))
	fmt.Println(top, total, err)
	t := template.Must(template.New("p").Funcs(template.FuncMap{"repeat": strings.Repeat}).Parse(page))
	if err := t.Execute(upper{os.Stdout}, top); err != nil {
		fmt.Println(err)
	}
	t.Execute(os.Stdout, []wordCount(nil))
	note := "a < b"
	it := Item{ID: 7, Title: "x & y", Tags: []string{"p", "q"}, When: time.Date(2025, 5, 6, 7, 8, 9, 0, time.FixedZone("", 3600)), Note: &note}
	b, err := xml.MarshalIndent(it, "", " ")
	fmt.Println(string(b), err)
	var back Item
	err = xml.Unmarshal(b, &back)
	fmt.Println(back.ID, back.Title, back.Tags, back.When.Equal(it.When), *back.Note, err)
	s, n, err := roundtrip(strings.Repeat("abc", 1000))
	fmt.Println(len(s), n < 100, err)
	fmt.Printf("%x\n", sha256.Sum256([]byte("go")))
	fmt.Println(base64.URLEncoding.EncodeToString([]byte{0xfb, 0xff, 1}))
	u, err := url.Parse("https://u:p@example.com:8080/a%20b/c?q=1&q=2&z=%26#frag")
	fmt.Println(u.Host, u.Port(), u.Path, u.Query()["q"], u.Query().Get("z"), u.Fragment, u.User, err)
	q := url.Values{"k": {"v w"}, "a": {"1", "ü"}}
	fmt.Println(q.Encode())
	for _, in := range []string{"12", "0x1f", "-9223372036854775809", "1_000", "abc", ""} {
		v, err := strconv.ParseInt(in, 0, 64)
		fmt.Println(v, err)
	}
	r := strings.NewReplacer("a", "1", "b", "2", "ab", "3")
	fmt.Println(r.Replace("abcab"), strings.Map(func(r rune) rune {
		if r == 'c' {
			return -1
		}
		return r + 1
	}, "abc"), strings.EqualFold("Straße", "STRASSE"), strings.Title("hello wörld"))
	before, after, ok := strings.Cut("key=val=x", "=")
	fmt.Printf("%q %q %v %q\n", before, after, ok, strings.SplitAfterN("a,b,c", ",", 2))
	d, err := time.ParseDuration("1h15m30.918273645s")
	fmt.Println(d, d.Round(time.Millisecond), d.Truncate(time.Minute), err)
	_, err = time.Parse(time.DateOnly, "2024-02-30")
	fmt.Println(err)
	pr, pw := io.Pipe()
	go func() {
		w := bufio.NewWriter(pw)
		defer pw.CloseWithError(io.ErrClosedPipe)
		defer w.Flush()
		for i := range 3 {
			fmt.Fprintf(w, "line %d\n", i)
		}
	}()
	all, err := io.ReadAll(io.TeeReader(io.LimitReader(pr, 10), upper{os.Stdout}))
	fmt.Printf("\n%q %v\n", all, err)
}
