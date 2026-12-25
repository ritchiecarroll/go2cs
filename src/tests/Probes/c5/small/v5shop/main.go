package main

import (
	"errors"
	"fmt"
	"html/template"
	"io"
	"math/big"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

type Money int64

func (m Money) String() string { return fmt.Sprintf("$%d.%02d", int64(m)/100, int64(m)%100) }

type Priced interface{ Price() Money }
type Named interface{ Name() string }
type Item interface {
	Priced
	Named
}

type base struct {
	name  string
	cents Money
}

func (b base) Name() string     { return b.name }
func (b base) Price() Money     { return b.cents }
func (b *base) Rename(s string) { b.name = s }

type Book struct {
	base
	Author string
	ISBN   *string
}

type Discounted struct {
	Item
	Pct int
}

func (d Discounted) Price() Money { return d.Item.Price() * Money(100-d.Pct) / 100 }

type Bundle []Item

func (b Bundle) Name() string {
	n := make([]string, len(b))
	for i := range b {
		n[i] = b[i].Name()
	}
	return strings.Join(n, "+")
}
func (b Bundle) Price() (t Money) {
	for _, i := range b {
		t += i.Price()
	}
	return
}

type Cart struct {
	items map[string]struct {
		Item
		qty int
	}
	order []string
	hooks []func(ev string, args ...any)
}

func (c *Cart) Add(i Item, qty int) (err error) {
	defer func(start int) {
		for _, h := range c.hooks {
			h("add", i.Name(), qty, "was", start, err)
		}
	}(len(c.order))
	if qty <= 0 {
		return &QtyError{i, qty}
	}
	if c.items == nil {
		c.items = make(map[string]struct {
			Item
			qty int
		})
	}
	e, ok := c.items[i.Name()]
	if !ok {
		c.order = append(c.order, i.Name())
		e.Item = i
	}
	e.qty += qty
	c.items[i.Name()] = e
	return nil
}

type QtyError struct {
	Item
	Qty int
}

func (q *QtyError) Error() string { return fmt.Sprintf("bad quantity %d for %s", q.Qty, q.Name()) }

type upper struct{ io.Writer }

func (u upper) Write(p []byte) (int, error) {
	return u.Writer.Write([]byte(strings.ToUpper(string(p))))
}

func main() {
	isbn := "978-0"
	b := &Book{base{"Go", 3999}, "K&R", &isbn}
	b.Rename("Go Book")
	mug := base{"Mug", 1250}
	c := Cart{hooks: []func(string, ...any){func(ev string, a ...any) { fmt.Println(ev, len(a), a) }}}
	c.Add(b, 1)
	c.Add(Discounted{mug, 20}, 3)
	c.Add(Bundle{b, mug}, 1)
	err := c.Add(mug, -1)
	var qe *QtyError
	fmt.Println(errors.As(err, &qe), qe.Qty, qe.Price())
	c.Add(b, 2)
	var total Money
	for _, n := range c.order {
		e := c.items[n]
		total += e.Price() * Money(e.qty)
		_, isBundle := e.Item.(Bundle)
		_, hasRename := e.Item.(interface{ Rename(string) })
		fmt.Printf("%-14s %2d x %8v %t %t\n", n, e.qty, e.Price(), isBundle, hasRename)
	}
	fmt.Println(total)
	t := template.Must(template.New("r").Funcs(template.FuncMap{"up": strings.ToUpper}).Parse(
		`{{define "row"}}<li title="{{.Name}}">{{.Name | up}}: {{.Price}}</li>{{end}}<ul>{{range $i, $x := .}}{{if $i}}, {{end}}{{template "row" $x}}{{else}}none{{end}}</ul>
`))
	if err := t.Execute(os.Stdout, []Item{b, &base{"<b>", 5}, Bundle{mug, mug}}); err != nil {
		fmt.Println(err)
	}
	t.Execute(upper{os.Stdout}, []Item(nil))
	re := regexp.MustCompile(`(?P<k>\w+)=(?P<v>[^;]*)`)
	fmt.Println(re.ReplaceAllString("a=1;b=two;c=", "${v}:${k}"), re.FindAllStringSubmatchIndex("a=1;b=22", -1), re.SubexpNames())
	u, err := url.Parse("https://u:p@ex.com:8080/a%20b/c?q=1&q=2&z=%26#frag")
	fmt.Println(u.Host, u.Port(), u.Path, u.Query()["q"], u.Query().Get("z"), u.Fragment, u.User, err)
	d := time.Date(2024, time.February, 29, 13, 4, 5, 0, time.UTC)
	fmt.Println(d.Format("Mon Jan _2 3:04PM 2006"), d.AddDate(1, 0, 0).Format(time.DateOnly), d.YearDay(), d.Add(36*time.Hour).Weekday())
	f := new(big.Int).MulRange(1, 30)
	r := big.NewRat(3, 4)
	r.Add(r, big.NewRat(5, 6))
	fmt.Println(f, r, r.FloatString(5))
	fmt.Printf("%v|%+v|%6.2f|%-5d|%05d|%x|%X|%q|%U|%e|%t|%p\n", mug, mug, 3.14159, 42, -42, "hi", []byte{1, 171}, 'x', '⌘', 12345.678, true, nil)
	fmt.Printf("%d %s %v %!\n", "str", 5, struct{ A any }{nil})
}
