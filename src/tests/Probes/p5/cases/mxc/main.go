package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image/color"
	"image/png"
	"strings"
	"time"

	"github.com/dop251/goja/file"
	"github.com/fogleman/gg"
	"github.com/jung-kurt/gofpdf"
	"github.com/microcosm-cc/bluemonday"
	"github.com/shopspring/decimal"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tetratelabs/wazero"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/vmihailenco/msgpack/v5"
	"github.com/xuri/excelize/v2"
	lua "github.com/yuin/gopher-lua"
	"gopkg.in/yaml.v2"
)

func try(name string, f func() error) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	fmt.Println("==", name)
	if err := f(); err != nil {
		fmt.Println(name, "error:", err)
	}
}

type rec struct {
	Name string         `msgpack:"n" yaml:"name"`
	Age  int8           `msgpack:"a,omitempty" yaml:"age,omitempty"`
	Tags []string       `yaml:"tags,flow"`
	M    map[string]any `yaml:"m"`
	T    time.Time      `yaml:"-"`
	P    *rec           `yaml:"p"`
}

func main() {
	try("lua", func() error {
		L := lua.NewState()
		defer L.Close()
		var out []string
		L.SetGlobal("emit", L.NewFunction(func(L *lua.LState) int { out = append(out, L.ToStringMeta(L.Get(1)).String()); return 0 }))
		err := L.DoString(`
local t = setmetatable({}, {__index=function(t,k) return k*2 end, __tostring=function() return "T!" end})
emit(t) emit(t[21]) emit(string.format("%5.2f|%q|%x", 3.14159, "a\nb", 255))
local function fib(n) if n < 2 then return n end return fib(n-1) + fib(n-2) end
emit(fib(18))
local co = coroutine.wrap(function(a) for i=1,3 do a = coroutine.yield(a*i) end return "done" end)
emit(co(5)) emit(co(7)) emit(co(9)) emit(co(1))
for w, n in string.gmatch("a=1, b=2", "(%w+)=(%w+)") do emit(w..n) end
local a = {5,2,8,1} table.sort(a, function(x,y) return x>y end) emit(table.concat(a, ","))
emit(select("#", pcall(error, {code=2}))) emit(({pcall(function() local x = nil; return x.y end)})[2])
emit(("x"):rep(3)..#"héy") emit(string.gsub("hello world", "o", "0", 1))
goto done
emit("skipped")
::done:: emit(2^53 % 7)
`)
		fmt.Println(strings.Join(out, " ; "))
		return err
	})
	try("wazero", func() error {
		ctx := context.Background()
		r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigInterpreter())
		defer r.Close(ctx)
		// (func (export "fac") (param i64) (result i64) recursive)
		mod := []byte{0, 0x61, 0x73, 0x6d, 1, 0, 0, 0, 1, 6, 1, 0x60, 1, 0x7e, 1, 0x7e, 3, 2, 1, 0, 7, 7, 1, 3, 'f', 'a', 'c', 0, 0, 0x0a, 0x17, 1, 0x15, 0, 0x20, 0, 0x50, 0x04, 0x7e, 0x42, 1, 0x05, 0x20, 0, 0x20, 0, 0x42, 1, 0x7d, 0x10, 0, 0x7e, 0x0b, 0x0b}
		m, err := r.Instantiate(ctx, mod)
		if err != nil {
			return err
		}
		v, err := m.ExportedFunction("fac").Call(ctx, 20)
		fmt.Println(v, err)
		_, err = r.Instantiate(ctx, []byte{0, 0x61, 0x73, 0x6d, 2, 0, 0, 0})
		return err
	})
	try("excel", func() error {
		f := excelize.NewFile()
		for i, row := range [][]any{{"n", "v", "t"}, {"a", 1.5, true}, {"b", 41, nil}} {
			c, _ := excelize.CoordinatesToCellName(1, i+1)
			if err := f.SetSheetRow("Sheet1", c, &row); err != nil {
				return err
			}
		}
		f.SetCellFormula("Sheet1", "B4", "SUM(B2:B3)*2")
		f.SetCellFormula("Sheet1", "C4", `IF(B2>1,CONCATENATE(A2,"-",A3),"no")`)
		st, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}, NumFmt: 4})
		if err != nil {
			return err
		}
		f.SetCellStyle("Sheet1", "B2", "B3", st)
		a, err := f.CalcCellValue("Sheet1", "B4")
		b, err2 := f.CalcCellValue("Sheet1", "C4")
		fmt.Println(a, err, b, err2)
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			return err
		}
		g, err := excelize.OpenReader(&buf)
		if err != nil {
			return err
		}
		rows, err := g.GetRows("Sheet1")
		fmt.Println(rows, g.GetSheetList())
		return err
	})
	try("pdf", func() error {
		p := gofpdf.New("P", "mm", "A4", "")
		p.SetCreationDate(time.Unix(0, 0).UTC())
		p.SetModificationDate(time.Unix(0, 0).UTC())
		p.SetCompression(false)
		p.AddPage()
		p.SetFont("Helvetica", "B", 16)
		p.CellFormat(40, 10, "Hello, world", "1", 0, "C", false, 0, "")
		p.Circle(50, 50, 20, "D")
		p.MultiCell(60, 5, strings.Repeat("words and more ", 12), "", "J", false)
		var b bytes.Buffer
		err := p.Output(&b)
		fmt.Printf("%d %x\n", b.Len(), sha256.Sum256(b.Bytes()))
		return err
	})
	try("gg", func() error {
		dc := gg.NewContext(64, 64)
		dc.SetColor(color.White)
		dc.Clear()
		dc.SetRGB(1, 0, 0)
		dc.DrawCircle(32, 32, 20)
		dc.FillPreserve()
		dc.SetRGBA(0, 0, 1, .5)
		dc.SetLineWidth(3)
		dc.Stroke()
		dc.RotateAbout(gg.Radians(30), 32, 32)
		dc.DrawRoundedRectangle(20, 20, 24, 12, 4)
		dc.Fill()
		var b bytes.Buffer
		err := png.Encode(&b, dc.Image())
		im := dc.Image()
		h := sha256.New()
		for y := range 64 {
			for x := range 64 {
				r, g, bb, a := im.At(x, y).RGBA()
				fmt.Fprint(h, r, g, bb, a)
			}
		}
		fmt.Printf("%d %x\n", b.Len(), h.Sum(nil))
		return err
	})
	try("json", func() error {
		j := `{"a":{"b":[1,2,{"c":"x\u00e9"}]},"n":1e3,"fr":[{"f":"T","l":"C","age":44},{"f":"R","l":"D","age":68}]}`
		for _, p := range []string{"a.b.#", "a.b.2.c", "n", "fr.#(age>50).f", "fr.#.age", "fr.#(l%\"C*\")#.f", "@pretty", "a.b.@reverse", "none", "{n,x:a.b.0}"} {
			fmt.Println(p, gjson.Get(j, p).Raw, gjson.Get(j, p).Type)
		}
		s, err := sjson.Set(j, "a.b.-1", map[string]int{"z": 1})
		s, _ = sjson.Delete(s, "fr.0")
		fmt.Println(s)
		return err
	})
	try("decimal", func() error {
		a := decimal.RequireFromString("1.10")
		b := decimal.NewFromFloat(3.3)
		fmt.Println(a.Add(b), a.Mul(b), b.Div(a), a.Div(decimal.NewFromInt(7)), b.Round(0), a.Cmp(b), b.Sub(a.Mul(decimal.NewFromInt(3))).IsZero(), decimal.NewFromInt(2).Pow(decimal.NewFromInt(100)))
		x, err := decimal.NewFromInt(2).PowWithPrecision(decimal.RequireFromString("0.5"), 30)
		fmt.Println(x, a.StringFixedBank(1), b.Truncate(0))
		return err
	})
	try("msgpack", func() error {
		r := rec{"bo", -3, []string{"x"}, map[string]any{"k": int64(7)}, time.Unix(5, 6).UTC(), &rec{Name: "in"}}
		b, err := msgpack.Marshal(&r)
		fmt.Printf("%x %v\n", b, err)
		var q rec
		err = msgpack.Unmarshal(b, &q)
		fmt.Println(q.Name, q.Age, q.Tags, q.M, q.T.UTC(), q.P.Name)
		y, _ := yaml.Marshal(r)
		fmt.Print(string(y))
		var m yaml.MapSlice
		e2 := yaml.Unmarshal([]byte("b: [1, 0x1f, ~, yes]\na: &x {k: 2001-01-02}\nc: *x\nd: |\n  t\n  u\n"), &m)
		fmt.Println(m, e2)
		return err
	})
	try("html", func() error {
		fmt.Println(bluemonday.UGCPolicy().Sanitize(`<a href="javascript:x()" onclick=1>t</a><b>ok</b><script>1</script><a href="http://e.com/?a=1&b">l</a><img src=x.png>`))
		m := minify.New()
		m.AddFunc("text/html", html.Minify)
		m.AddFunc("text/css", css.Minify)
		m.AddFunc("application/javascript", js.Minify)
		s, err := m.String("text/html", `<!doctype html><html><head><style> a { color : #ff0000 ; margin: 0px 0px } </style></head><body> <p class="a"> x  <b> y </b> </p><script> var abc = function ( foo ) { return foo + 1 ; } ; </script></body></html>`)
		fmt.Println(s)
		s, err2 := m.String("application/javascript", `function f(longname, b) { if (longname) { return b } else { return longname ? 1 : 2 } } let z = {"a": 1, b: f}`)
		fmt.Println(s, err2)
		return err
	})
	fmt.Println(file.NewFile("a", "x\ny", 0).Position(3))
}
