package main

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"text/template"
	"os"
	"time"
	"unicode/utf8"
)

type R struct {
	k string
	v int
}
type byV []R

func (b byV) Len() int           { return len(b) }
func (b byV) Less(i, j int) bool { return b[i].v < b[j].v }
func (b byV) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

func main() {
	for _, s := range []string{"0", "-0", "+5", "007", "0x10", "1_000", "", " 1", "9223372036854775807", "9223372036854775808", "-9223372036854775808", "abc", "1.5", "0b11", "0o7", "٣"} {
		i, e := strconv.Atoi(s)
		j, e2 := strconv.ParseInt(s, 0, 16)
		k, e3 := strconv.ParseUint(s, 10, 64)
		fmt.Println(strconv.Quote(s), i, e, "|", j, e2, "|", k, e3)
	}
	for _, s := range []string{"1.5", "1e400", "-1e400", "nan", "-inf", "Infinity", "0x1p-2", "1e-400", "1_0.5", ".5", "5.", "1e", "", "0.1", "1.7976931348623159e308", "4.9e-324", "2.4e-324", "+1", "1.00000000000000011102230246251565"} {
		f, e := strconv.ParseFloat(s, 64)
		g, e2 := strconv.ParseFloat(s, 32)
		fmt.Println(s, f, e, "|", g, e2)
	}
	for _, s := range []string{"1", "t", "TRUE", "True", "tRUE", "0", "F", ""} {
		b, e := strconv.ParseBool(s)
		fmt.Print(b, e, ";")
	}
	fmt.Println()
	for _, f := range []float64{0, math.Copysign(0, -1), 1, 0.1, 1.0 / 3, 1e21, 1e20, 123456789, 1e-5, 100, 2.5, 3.5, math.Pi * 1e10, math.MaxFloat64, 5e-324, math.NaN(), math.Inf(1), 0.000001234, 1.005} {
		fmt.Println(strconv.FormatFloat(f, 'f', -1, 64), strconv.FormatFloat(f, 'e', 3, 64), strconv.FormatFloat(f, 'g', -1, 64), strconv.FormatFloat(f, 'G', 5, 64), strconv.FormatFloat(f, 'f', 2, 64), strconv.FormatFloat(f, 'f', 0, 64), strconv.FormatFloat(f, 'x', -1, 64), strconv.FormatFloat(f, 'b', -1, 64), strconv.FormatFloat(f, 'g', -1, 32))
	}
	fmt.Println(strconv.FormatInt(-255, 16), strconv.FormatInt(math.MinInt64, 2), strconv.FormatUint(math.MaxUint64, 36), strconv.Itoa(-0), strconv.AppendInt([]byte("x"), 5, 10))
	for _, s := range []string{"a\tb\"c'\\", "é世\u200b\xff\x00\x7f", "`", "\U0001F600", "\ufeff", "\u00a0"} {
		fmt.Println(strconv.Quote(s), strconv.QuoteToASCII(s), strconv.QuoteToGraphic(s), strconv.CanBackquote(s), len(s), utf8.RuneCountInString(s), utf8.ValidString(s))
	}
	for _, s := range []string{`"a\n"`, "`a\\n`", `'x'`, `"bad`, `"\u00e9\x41\101"`, `'ab'`, `""`} {
		r, e := strconv.Unquote(s)
		fmt.Printf("%q %v;", r, e)
	}
	fmt.Println(strconv.QuoteRune('☺'), strconv.QuoteRune('\''), strconv.QuoteRune(-1))
	_, e := strconv.Atoi("x")
	var ne *strconv.NumError
	fmt.Println(errors.As(e, &ne), ne.Func, ne.Num, ne.Err == strconv.ErrSyntax, errors.Is(e, strconv.ErrSyntax))

	rs := []R{}
	for i := range 40 {
		rs = append(rs, R{string(rune('A' + i)), i * 7 % 4})
	}
	a := slices.Clone(rs)
	sort.Stable(byV(a))
	fmt.Println(a)
	a = slices.Clone(rs)
	sort.SliceStable(a, func(i, j int) bool { return a[i].v > a[j].v })
	fmt.Println(a)
	a = slices.Clone(rs)
	slices.SortStableFunc(a, func(x, y R) int { return cmp.Compare(x.v, y.v) })
	fmt.Println(a)
	a = slices.Clone(rs)
	sort.Slice(a, func(i, j int) bool { return a[i].v < a[j].v })
	fmt.Println(a)
	a = slices.Clone(rs)
	sort.Sort(byV(a))
	fmt.Println(a)
	a = slices.Clone(rs)
	sort.Sort(sort.Reverse(byV(a)))
	fmt.Println(a)
	a = slices.Clone(rs)
	slices.SortFunc(a, func(x, y R) int { return cmp.Compare(x.v, y.v) })
	fmt.Println(a)
	fs := []float64{3, math.NaN(), -1, math.Inf(1), math.Copysign(0, -1), 0, math.Inf(-1), math.NaN()}
	sort.Float64s(fs)
	fmt.Println(fs)
	slices.Sort(fs)
	fmt.Println(fs, slices.Max([]float64{1, math.NaN()}))
	ss := []string{"b", "B", "a", "é", "z", "", "ab", "_", "Z", "10", "9"}
	sort.Strings(ss)
	fmt.Printf("%q %d\n", ss, sort.SearchStrings(ss, "b"))
	fmt.Println(sort.Search(10, func(i int) bool { return i*i >= 50 }), sort.SearchInts([]int{1, 3, 5}, 4), strings.Compare("a", "B"), "a" < "B", "é" > "z")

	t := time.Date(2024, 2, 29, 13, 4, 5, 67890000, time.UTC)
	for _, l := range []string{time.RFC3339Nano, time.RFC1123Z, time.Kitchen, time.ANSIC, time.RFC850, time.UnixDate, time.StampMicro, "2006-1-2 3:4:5 pm Jan January Mon Monday _2 002 __2 06 01 .000 ,000 .999 Z07:00 -07 MST", "15h04m05.0s", "20060102150405"} {
		fmt.Println(t.Format(l), "|", t.In(time.FixedZone("XX", -5*3600-1800)).Format(l))
	}
	fmt.Println(t, t.Unix(), t.UnixNano(), t.YearDay(), t.Weekday(), t.Month(), t.Truncate(time.Hour).Format(time.TimeOnly), t.Round(24*time.Hour).Format(time.DateOnly))
	y, w := t.ISOWeek()
	fmt.Println(y, w, t.AddDate(1, 0, 0), t.AddDate(0, 1, 2), t.Add(-36*time.Hour), t.Sub(time.Unix(0, 0)), time.Time{}, time.Time{}.IsZero(), time.Time{}.Unix())
	for _, d := range []time.Duration{0, 1, 1500, 1500000, time.Second, 90 * time.Second, 25*time.Hour + 3*time.Millisecond, -time.Minute, math.MaxInt64, math.MinInt64} {
		fmt.Print(d, " ", d.Seconds(), " ", d.Round(time.Second), " ", d.Truncate(time.Minute), ";")
	}
	fmt.Println()
	for _, x := range [][2]string{{time.RFC3339, "2024-02-30T00:00:00Z"}, {time.RFC3339, "2024-02-29T00:00:00+05:30"}, {"2006-01-02", "2024-13-01"}, {"Jan _2 2006", "Feb  3 2021"}, {"15:04", "25:00"}, {"2006-01-02 MST", "2020-01-02 PST"}, {time.DateOnly, "x"}, {time.DateOnly, "2024-01-01z"}, {"3:04PM", "12:05AM"}} {
		p, e := time.Parse(x[0], x[1])
		fmt.Println(p, e)
	}
	for _, s := range []string{"1h30m", "1.5s", "-2us", "1d", "", "5", ".5h", "1h-2m", "3000000h", "0"} {
		d, e := time.ParseDuration(s)
		fmt.Print(d, " ", e, ";")
	}
	fmt.Println()
	fmt.Println(time.Month(13), time.Weekday(8), time.UnixMilli(-1).UTC(), t.Equal(t.In(time.FixedZone("", 3600))), t == t.UTC(), t.Compare(t.Add(1)), t.Before(t))
	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	fmt.Fprintln(tw, "a\tbbb\tc")
	fmt.Fprintln(tw, "aaaa\tb\tccc")
	tw.Flush()
	tp := template.Must(template.New("x").Funcs(template.FuncMap{"up": strings.ToUpper}).Parse(`{{range $i, $e := .L}}{{if $i}}, {{end}}{{$e.K | up | printf "%q"}}:{{len $e.V}}{{else}}none{{end}} {{with .M}}{{.b}}{{index . "a"}}{{end}} {{if and (eq .N 3) (gt .N 2)}}yes{{end}} {{range $k, $v := .M}}{{$k}}={{$v}};{{end}} {{.Missing}} {{printf "%05.1f" 3.14159}} {{html "<a>"}} {{slice "abcdef" 1 3}} {{not true}} {{.F 3}}
`))
	type E struct {
		K string
		V []int
	}
	err := tp.Execute(os.Stdout, map[string]any{"L": []E{{"a", nil}, {"b", []int{1}}}, "M": map[string]int{"b": 2, "a": 1}, "N": 3, "F": 1})
	fmt.Println(err)
	fmt.Println(strings.Title("hello wOrld"), strings.EqualFold("Straße", "STRASSE"), strings.EqualFold("K", "\u212a"), strings.ToUpper("ßéǆ"), strings.ToLower("İΣ"), strings.ToTitle("ǆ"), strings.Fields(" a  b\u00a0c\u2003d "), strings.Map(func(r rune) rune {
		if r == 'a' {
			return -1
		}
		return r + 1
	}, "abc"))
	fmt.Printf("%q %q %q %q %q\n", strings.Split("", ","), strings.Split("abc", ""), strings.SplitN("a,b,c", ",", 2), strings.SplitAfter("a,b", ","), strings.FieldsFunc("a1b22c", func(r rune) bool { return r >= '0' && r <= '9' }))
}
