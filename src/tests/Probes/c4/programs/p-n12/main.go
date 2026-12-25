package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/xml"
	"flag"
	"fmt"
	"log/slog"
	"math/big"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"text/tabwriter"
	"text/template"
	"time"
	"unicode"
	"unicode/utf8"
)

type Lv int

func (l Lv) String() string { return [...]string{"lo", "hi"}[l] }

type E struct{ c int }

func (e *E) Error() string { return "E" + strconv.Itoa(e.c) }

type G struct{ a int }

func (g G) GoString() string           { return "G!" }
func (g G) Format(s fmt.State, r rune) { w, ok := s.Width(); fmt.Fprintf(s, "<%c %d %v %v>", r, w, ok, s.Flag('+')) }

type Person struct {
	XMLName xml.Name `xml:"person"`
	ID      int      `xml:"id,attr"`
	Name    string   `xml:"name>first"`
	Tags    []string `xml:"tag"`
	Note    string   `xml:",comment"`
}
type N struct {
	P *int
	L Lv
	M map[string]Lv
	S []Lv
	E error
	I any
	F func()
	B []byte
	A [2]bool
	T struct{ x, y any }
}

func main() {
	fmt.Println(Lv(1), []Lv{0, 1}, map[Lv]Lv{1: 0}, &E{3}, struct{ L Lv }{1}, []any{Lv(0), nil, &E{1}})
	fmt.Println(Lv(7))
	var pe *E
	fmt.Printf("%v %d %s %x %q\n", Lv(1), Lv(1), Lv(0), Lv(1), Lv(1))
	fmt.Println(pe)
	n := N{M: map[string]Lv{"b": 1, "a": 0}, S: []Lv{1}, E: &E{2}, I: 3, B: []byte("hi")}
	fmt.Printf("%v\n%+v\n%#v\n", n, n, n)
	fmt.Printf("%v %+5v %s %#v %d\n", G{1}, G{1}, G{1}, G{1}, []G{{1}})
	fmt.Printf("%!|%z|%d|%s|%d %d\n", 1, "s", 5, 1)
	fmt.Printf("%[2]d %[1]d %d %[5]d %[2]*[1]d|%-*d|%.*f\n", 1, 2, 5, 3, 2, 3.14159)
	fmt.Printf("%5t|%-7s|%07d|%+d|%x|%X|% x|%#x|%#o|%b|%c|%U|%#U|%e\n", true, "ab", -42, 7, "hi", []byte{171}, "abc", 255, 8, 5, 0x4e16, 0x4e16, 0x4e16, 1234.5678)
	fmt.Printf("%q %+q %#q %x %q %q\n", "a\n\"é", "é", "a`b", -255, 'x', []string{"a", "b"})
	fmt.Printf("%6.2f|%-10s|%10s|%.2s|%.3q|%t|%v|%p\n", 3.14159, "é", "日本", "日本語", "abcdef", false, struct{}{}, nil)
	fmt.Printf("%s %v %d %s\n", nil, nil, nil, []any{1, "a", nil})
	fmt.Printf("%T %T %T %T %T\n", nil, n.F, n.T, &n.P, map[Lv][]*E{})
	fmt.Printf("%s|%v|%s\n", []byte("x"), []byte("x"), [2]byte{65, 66})
	fmt.Printf("%08b|%o|%O|%x|%#b|%+.2e|%g\n", -5, 64, 64, 3.5, 5, 0.0, 1e6)
	fmt.Printf("%v %v\n", errors(), [3][2]int{{1, 2}})
	fmt.Println(fmt.Sprint("a", 1, 2, "b", "c", 3.0, nil, nil), fmt.Sprintln("x", 1))
	_, err := strconv.Atoi("12a")
	_, err2 := strconv.ParseInt("300", 10, 8)
	_, err3 := strconv.ParseFloat("1e999", 64)
	_, err4 := strconv.ParseBool("maybe")
	_, err5 := strconv.ParseUint("-1", 0, 0)
	fmt.Println(err, err2, err3, err4, err5)
	fmt.Println(strconv.Quote("a\t\x00é\u200b\xff"), strconv.QuoteToASCII("日"), strconv.FormatFloat(1.0/3, 'f', -1, 32), strconv.FormatInt(-255, 36), strconv.AppendQuoteRune(nil, '☺'))
	fmt.Println(strconv.Unquote(`"a\nb"`))
	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	fmt.Fprintln(tw, "a\tbbb\tc")
	fmt.Fprintln(tw, "aaaa\tb\tccccc")
	tw.Flush()
	t := template.Must(template.New("t").Funcs(template.FuncMap{"up": strings.ToUpper}).Parse(`{{range $i, $e := .L}}{{if $i}}, {{end}}{{$e.N | printf "%-3s" | up}}{{else}}none{{end}} {{with .M}}{{.k}} {{index . "z"}}{{end}} {{len .L}} {{eq 1 1.0 | not}}` + "\n"))
	fmt.Println(t.Execute(os.Stdout, map[string]any{"L": []struct{ N string }{{"a"}, {"b"}}, "M": map[string]int{"k": 4}}))
	r := csv.NewReader(strings.NewReader("a,\"b\"\"c\",d\n1,2\n"))
	fmt.Println(r.Read())
	fmt.Println(r.Read())
	b, err := xml.MarshalIndent(Person{ID: 1, Name: "A&B", Tags: []string{"x", "y"}, Note: "n"}, "", " ")
	fmt.Println(string(b), err)
	var p Person
	fmt.Println(xml.Unmarshal(b, &p), p)
	fmt.Println(hex.Dump([]byte("0123456789abcdefXY")), base64.RawURLEncoding.EncodeToString([]byte{255, 254, 253, 1}))
	_, err = base64.StdEncoding.DecodeString("a$b=")
	fmt.Println(err)
	u, err := url.Parse("http://u:p@h.com:80/a%20b/../c?q=1&q=2&z=%C3%A9#f")
	fmt.Println(u, err, u.Host, u.Port(), u.Path, u.Query()["q"], u.Query().Encode(), u.User, u.JoinPath("..", "x"))
	_, err = url.Parse("http://a b/%zz")
	fmt.Println(err)
	re := regexp.MustCompile(`(?P<k>\w+)=(?P<v>\d*)`)
	fmt.Println(re.FindAllStringSubmatch("a=1 b= c=33", -1), re.ReplaceAllString("a=1 b=2", "${v}:$k"), re.SubexpNames(), re.FindStringIndex("  q=5"), re.MatchString("="))
	_, err = regexp.Compile("a(b")
	fmt.Println(err)
	x, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	fmt.Println(new(big.Int).Exp(x, big.NewInt(3), big.NewInt(1000007)), new(big.Int).Neg(x), new(big.Int).Rsh(x, 60), big.NewRat(6, -4), new(big.Int).Quo(big.NewInt(-7), big.NewInt(2)), new(big.Int).Div(big.NewInt(-7), big.NewInt(2)))
	tm := time.Date(2024, 2, 30, 25, 61, 61, 123456789, time.FixedZone("X", -3*3600-1800))
	fmt.Println(tm, tm.UTC().Format(time.RFC3339Nano), tm.Format("Mon Jan _2 3:04PM .000 -07:00 MST 002"), tm.YearDay(), tm.Weekday(), tm.Truncate(time.Hour).Format(time.Kitchen))
	_, err = time.Parse("2006-01-02", "2024-13-01")
	fmt.Println(err, time.Duration(1500)*time.Millisecond, time.Duration(0), time.Duration(-1), 90*time.Minute, (90 * time.Second).Minutes(), time.Duration(1<<63-1))
	fmt.Println(time.ParseDuration("1h15m30.918273645s"))
	fmt.Println(time.ParseDuration("5x"))
	fmt.Println(tm.AddDate(0, 1, 0).Sub(tm), time.Time{}, time.Time{}.IsZero(), time.Unix(0, 0).UTC(), tm.Month(), time.Month(13))
	sc := bufio.NewScanner(strings.NewReader("one two\nthree"))
	sc.Split(bufio.ScanWords)
	for sc.Scan() {
		fmt.Print(sc.Text(), "|")
	}
	fmt.Println()
	h := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
		if a.Key == "time" {
			return slog.Attr{}
		}
		return a
	}}))
	h.With("a", 1).WithGroup("g").Info("msg here", "k", Lv(1), "e", &E{4}, "d", time.Second, slog.Group("h", "z", []int{1}), "odd")
	fs := flag.NewFlagSet("prog", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)
	num := fs.Int("n", 3, "the `count`")
	dur := fs.Duration("d", time.Second, "wait")
	fmt.Println(fs.Parse([]string{"-n=5", "--d", "2m", "x", "-n"}), *num, *dur, fs.Args())
	fmt.Println(fs.Parse([]string{"-n", "z"}))
	fmt.Println(utf8.RuneCountInString("a\xffé"), []rune("a\xffé"), []byte("é"), strings.ToTitle("ǆ"), strings.Fields(" a  b "), strings.Title("hello wor-ld"), unicode.IsUpper('É'), strings.EqualFold("ß", "SS"), strings.Map(func(r rune) rune {
		if r == 'a' {
			return -1
		}
		return r + 1
	}, "abc"))
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%s", pe2())
	fmt.Println(buf.String())
	var i1 int
	var s1 string
	c, err := fmt.Sscanf("7 abc", "%d %s", &i1, &s1)
	fmt.Println(c, err, i1, s1)
	c, err = fmt.Sscan("x", &i1)
	fmt.Println(c, err)
}

type pn struct{}

func (pn) Error() string { panic("in error") }
func pe2() error         { return pn{} }
func errors() error      { return fmt.Errorf("a: %w, %w", &E{1}, &E{2}) }
