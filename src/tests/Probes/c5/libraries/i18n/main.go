package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/dustin/go-humanize"
	"github.com/gosimple/slug"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/cases"
	"golang.org/x/text/collate"
	"golang.org/x/text/currency"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
	"golang.org/x/text/message"
	"golang.org/x/text/number"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/bidi"
	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/width"
)

func main() {
	b := i18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	b.RegisterUnmarshalFunc("json", json.Unmarshal)
	_, err := b.ParseMessageFileBytes([]byte("Hello = \"Hola {{.Name}}\"\n[Cats]\none = \"{{.Name}} tiene {{.PluralCount}} gato.\"\nother = \"{{.Name}} tiene {{.PluralCount}} gatos.\"\n"), "active.es.toml")
	fmt.Println(err)
	_, err = b.ParseMessageFileBytes([]byte(`{"Cats":{"one":"{{.PluralCount}} кот","few":"{{.PluralCount}} кота","many":"{{.PluralCount}} котов","other":"{{.PluralCount}} кота."}}`), "active.ru.json")
	fmt.Println(err, b.LanguageTags())
	cats := &i18n.Message{ID: "Cats", One: "{{.Name}} has {{.PluralCount}} cat.", Other: "{{.Name}} has {{.PluralCount}} cats."}
	for _, l := range []string{"en", "es-MX", "ru", "fr", "es;q=0.5, ru;q=0.9"} {
		loc := i18n.NewLocalizer(b, l)
		for _, n := range []any{1, 2, 5, "1.5"} {
			s, tag, err := loc.LocalizeWithTag(&i18n.LocalizeConfig{DefaultMessage: cats, TemplateData: map[string]any{"Name": "Nick", "PluralCount": n}, PluralCount: n})
			fmt.Print(s, " ", tag, " ", err, "; ")
		}
		fmt.Println()
	}
	_, err = i18n.NewLocalizer(b, "en").Localize(&i18n.LocalizeConfig{MessageID: "None"})
	fmt.Println(err)
	m := language.NewMatcher([]language.Tag{language.English, language.BritishEnglish, language.MustParse("zh-Hant"), language.MustParse("sr-Latn")})
	for _, a := range []string{"en-AU, fr", "zh-TW", "hr", "xx, *;q=0.1", "bad!!"} {
		t, i := language.MatchStrings(m, a)
		fmt.Println(a, t, i)
	}
	for _, t := range []language.Tag{language.English, language.German, language.MustParse("hi"), language.French, language.MustParse("de-CH")} {
		p := message.NewPrinter(t)
		p.Printf("%d %.2f %v %v %v\n", 1234567, 9876.543, number.Percent(0.256), number.Decimal(0.000123, number.MaxFractionDigits(5)), currency.Symbol(currency.EUR.Amount(12.5)))
	}
	fmt.Println(display.English.Languages().Name(language.Swahili), display.Self.Name(language.Japanese), display.German.Regions().Name(language.MustParseRegion("US")), display.Tags(language.French).Name(language.MustParse("nl-BE")))
	fmt.Println(cases.Title(language.English).String("hello wORLD o'neil"), cases.Upper(language.Turkish).String("ıi"), cases.Lower(language.Und).String("ΣΑΣ"), cases.Fold().String("Straße"), cases.Title(language.Dutch, cases.NoLower).String("ijsland"))
	words := []string{"zebra", "Äpfel", "apfel", "Zoo", "öl", "ol", "résumé", "resume", "10", "9"}
	for _, c := range []*collate.Collator{collate.New(language.German), collate.New(language.Swedish), collate.New(language.English, collate.Numeric, collate.IgnoreCase)} {
		w := append([]string(nil), words...)
		c.SortStrings(w)
		fmt.Println(w, c.CompareString("a", "Á"))
	}
	fmt.Printf("%+q %+q %v %v\n", norm.NFD.String("éﬁ한"), norm.NFKC.String("e\u0301ﬁ½"), norm.NFC.IsNormalString("e\u0301"), norm.NFC.QuickSpanString("abce\u0301"))
	e, _ := charmap.Windows1252.NewEncoder().String("€é")
	_, err = charmap.ISO8859_1.NewEncoder().String("€")
	j, _ := japanese.ShiftJIS.NewEncoder().String("日本")
	k, _, err2 := transform.String(japanese.ShiftJIS.NewDecoder(), j+"\xff")
	fmt.Printf("%x %v %x %q %v\n", e, err, j, k, err2)
	fmt.Println(width.Widen.String("aｱ1"), width.Narrow.String("Ａア"), width.LookupRune('世').Kind())
	var par bidi.Paragraph
	par.SetString("abc עברית 123 def")
	o, err := par.Order()
	for i := range o.NumRuns() {
		r := o.Run(i)
		fmt.Printf("%q %v ", r.String(), r.Direction())
	}
	fmt.Println(err)
	fmt.Println(humanize.Bytes(82854982), humanize.IBytes(82854982), humanize.Comma(-6582491), humanize.Ordinal(193), humanize.Ftoa(2.24), humanize.SI(0.0000000022, "F"), humanize.FormatFloat("#,###.##", 12345.6789), humanize.RelTime(time.Unix(0, 0), time.Unix(86400*40, 0), "ago", "later"))
	n, err := humanize.ParseBytes("42 MB")
	fmt.Println(n, err, slug.Make("Hellö Wörld хелло ворлд ñ & more!"), slug.MakeLang("Diese & Dass", "de"), strings.ToTitle("ǆ"))
}
