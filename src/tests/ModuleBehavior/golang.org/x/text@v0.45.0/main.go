package main

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/collate"
	"golang.org/x/text/currency"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/unicode/utf32"
	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
	"golang.org/x/text/message"
	"golang.org/x/text/message/catalog"
	"golang.org/x/text/number"
	"golang.org/x/text/runes"
	"golang.org/x/text/search"
	"golang.org/x/text/secure/precis"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/bidi"
	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/width"
)

type row struct {
	Tag  language.Tag
	Name string
}

func main() {
	rows := []row{{language.Dutch, "ijsland"}, {language.Turkish, "istanbul ışık"}, {language.Greek, "ὀδυσσεύς"}}
	for _, r := range rows {
		c := r
		c.Name = cases.Title(r.Tag).String(r.Name)
		fmt.Println(c.Tag, c.Name, cases.Upper(r.Tag).String(r.Name), cases.Fold().String(c.Name), r == c, display.Self.Name(r.Tag), display.English.Languages().Name(r.Tag))
	}
	m := language.NewMatcher([]language.Tag{language.English, language.BritishEnglish, language.Make("sr-Latn"), language.Make("zh-Hant")})
	for _, s := range []string{"en-AU;q=0.8, fr", "hr", "zh-TW", "xx"} {
		tags, _, err := language.ParseAcceptLanguage(s)
		t, i, conf := m.Match(tags...)
		base, _ := t.Base()
		fmt.Println(t, i, conf, base, err)
	}
	words := []string{"zoo", "öl", "ål", "ost", "Zoo", "file10", "file9"}
	collate.New(language.Swedish, collate.Numeric).SortStrings(words)
	fmt.Println(words)
	p := message.NewPrinter(language.German)
	p.Println(1234567.891, number.Percent(0.256), number.Decimal(0.1, number.MinFractionDigits(3)), currency.Symbol(currency.EUR.Amount(12.5)))
	cat := catalog.NewBuilder()
	cat.Set(language.English, "%d files", plural.Selectf(1, "%d", "=0", "no files", "one", "one file", "other", "%[1]d files"))
	q := message.NewPrinter(language.English, message.Catalog(cat))
	for i := range 3 {
		fmt.Println(q.Sprintf("%d files", i))
	}
	b, err := charmap.Windows1252.NewEncoder().Bytes([]byte("café €"))
	fmt.Printf("%x %v\n", b, err)
	back, _ := charmap.Windows1252.NewDecoder().String(string(b))
	j, _ := japanese.ShiftJIS.NewEncoder().String("日本")
	e, _ := htmlindex.Get("latin1")
	n, _ := htmlindex.Name(e)
	u, _ := io.ReadAll(transform.NewReader(strings.NewReader("ab"), utf32.UTF32(utf32.BigEndian, utf32.IgnoreBOM).NewEncoder()))
	fmt.Printf("%s %x %s %x\n", back, j, n, u)
	strip := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	s, k, err := transform.String(strip, "Éléphant à Zürich")
	fmt.Println(s, k, err, norm.NFC.IsNormalString("e\u0301"), len(norm.NFKC.String("ﬁ①")))
	var it norm.Iter
	it.InitString(norm.NFD, "é́x")
	for !it.Done() {
		fmt.Printf("%q ", it.Next())
	}
	fmt.Println(width.Narrow.String("ＡＢｃ"), width.LookupRune('世').Kind())
	x, err := precis.UsernameCaseMapped.String("Ａlice")
	_, err2 := precis.UsernameCaseMapped.String("a b")
	fmt.Println(x, err, err2)
	start, end := search.New(language.English, search.IgnoreCase, search.IgnoreDiacritics).IndexString("un CAFÉ noir", "cafe")
	fmt.Println(start, end)
	var par bidi.Paragraph
	par.SetString("abc אבג 12")
	o, err := par.Order()
	for i := range o.NumRuns() {
		r := o.Run(i)
		fmt.Print(r.String(), " ", r.Direction(), ";")
	}
	fmt.Println(err)
}
