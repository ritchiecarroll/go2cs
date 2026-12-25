// I9Class2Probe REACH BATCH 6: a LOCAL probe (not banked, not committed). Class 2 over the atlas top 25: values that
// REFLECTION builds (reflect.New/MakeMap/MakeSlice/Set/Append/Call, DeepEqual-style walks, unsafe reflect bypasses),
// exercised through the TLS-free reflection cores the top-25 modules rest on. The top-25 roots themselves (testify,
// viper, gin, zap, apimachinery runtime, client-go, ...) close over net/http or crypto/tls and stay off this box.
//   viper's cores: go-viper/mapstructure/v2, spf13/cast, pelletier/go-toml/v2      zap's: zapcore
//   gin's: go-playground/validator/v10       testify's: go-spew, objx, go-difflib
//   apimachinery/client-go's: conversion (+ its forked DeepEqual), runtime/schema, api/resource, labels, util/json,
//   structured-merge-diff value, sigs.k8s.io/json, json-iterator + reflect2, fxamacker/cbor
//   non-reflective controls: x/net/html, x/net/idna, x/sys/windows
// Every case prints one deterministic line. "list" prints the case names. Off-list packages must not be in the
// closure; `go list -deps` is checked before every run.
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/fxamacker/cbor/v2"
	"github.com/go-playground/validator/v10"
	"github.com/go-viper/mapstructure/v2"
	jsoniter "github.com/json-iterator/go"
	"github.com/modern-go/reflect2"
	toml "github.com/pelletier/go-toml/v2"
	"github.com/pmezard/go-difflib/difflib"
	"github.com/spf13/cast"
	"github.com/stretchr/objx"
	"go.uber.org/zap/zapcore"
	"golang.org/x/net/html"
	"golang.org/x/net/idna"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/conversion"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime/schema"
	kjson "k8s.io/apimachinery/pkg/util/json"
	sjson "sigs.k8s.io/json"
	"sigs.k8s.io/structured-merge-diff/v6/value"
)

type probe struct {
	name string
	run  func() string
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func oneLine(s string) string { return strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "|") }

// mapstructure: a generic map decoded into structs, slices of structs, maps, pointers and a squashed embed.
type msLimits struct {
	CPU string
	Mem int
}
type msBase struct {
	Owner string
}
type msSvc struct {
	msBase  `mapstructure:",squash"`
	Name    string
	Port    int
	Tags    []string
	Limits  map[string]msLimits
	Backups []msLimits
	Next    *msLimits
	Timeout time.Duration
	Extra   map[string]any `mapstructure:",remain"`
}

// go-toml.
type tmServer struct {
	Host  string   `toml:"host"`
	Ports []int    `toml:"ports"`
	Roles []string `toml:"roles"`
}
type tmDoc struct {
	Title   string              `toml:"title"`
	Servers map[string]tmServer `toml:"servers"`
	Clients []tmServer          `toml:"clients"`
	Any     map[string]any      `toml:"any"`
}

// zapcore reflected field.
type zr struct {
	A int               `json:"a"`
	B []string          `json:"b"`
	M map[string][2]int `json:"m"`
}

// validator.
type vAddr struct {
	City string `validate:"required"`
	Zip  string `validate:"len=5,numeric"`
}
type vUser struct {
	Name   string         `validate:"required,min=3"`
	Email  string         `validate:"required,email"`
	Age    int            `validate:"gte=0,lte=130"`
	Tags   []string       `validate:"dive,required"`
	Scores map[string]int `validate:"dive,keys,required,endkeys,gt=0"`
	Addr   *vAddr         `validate:"required"`
	Pairs  [][2]int       `validate:"dive,len=2"`
}

// go-spew: unexported fields (the unsafe bypass), a cycle, maps sorted.
type spT struct {
	A int
	b string
	M map[string][]int
	P *spT
	q [2]float32
}

// conversion: the forked reflect DeepEqual with a custom equality.
type cvInner struct {
	Q resource.Quantity
	L []int
}
type cvOuter struct {
	Name string
	In   cvInner
	M    map[string]*cvInner
}
type cvSrc struct {
	X int
	S []string
}
type cvDst struct {
	Y string
	N int
}

// structured-merge-diff value over a reflected struct.
type smdT struct {
	A int64            `json:"a"`
	B []string         `json:"b,omitempty"`
	M map[string]int64 `json:"m"`
	P *smdT            `json:"p,omitempty"`
}

// sigs.k8s.io/json.
type sjT struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// json-iterator / reflect2.
type jiT struct {
	ID    int               `json:"id"`
	Tags  []string          `json:"tags"`
	Attrs map[string]string `json:"attrs"`
	Inner *jiT              `json:"inner,omitempty"`
	Arr   [3]uint8          `json:"arr"`
}
type r2T struct {
	A int
	B string
	C []float64
}

// cbor.
type cbT struct {
	A int                `cbor:"1,keyasint"`
	B string             `cbor:"2,keyasint"`
	L []uint16           `cbor:"3,keyasint,omitempty"`
	M map[string]float64 `cbor:"4,keyasint"`
	F [2]bool            `cbor:"5,keyasint"`
}

// The table is built inside a function: func literals in a package-level var initializer hit the
// VARINIT-LAMBDA-ADDR-LIFT defect (P4), which would confound this batch.
func probeList() []probe {
	return []probe{
		{"mapstructure.Decode", func() string {
			in := map[string]any{
				"Owner": "ops", "Name": "api", "Port": "8080", "Tags": []any{"a", "b"},
				"Limits":  map[string]any{"web": map[string]any{"CPU": "500m", "Mem": 256}},
				"Backups": []any{map[string]any{"CPU": "1", "Mem": "64"}, map[string]any{"CPU": "2"}},
				"Next":    map[string]any{"CPU": "3", "Mem": 9},
				"Timeout": "1m30s", "Zone": "eu", "Weight": 3,
			}
			var out msSvc
			dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
				DecodeHook: mapstructure.StringToTimeDurationHookFunc(), WeaklyTypedInput: true, Result: &out,
			})
			must(err)
			must(dec.Decode(in))
			var back map[string]any
			must(mapstructure.Decode(out.Limits["web"], &back))
			var nums []int
			must(mapstructure.WeakDecode([]any{"1", 2, 3.0}, &nums))
			return fmt.Sprintf("%s %s %d %v %v %v %v %v %v %v %v", out.Owner, out.Name, out.Port, out.Tags, out.Limits,
				out.Backups, *out.Next, out.Timeout, out.Extra, back, nums)
		}},
		{"cast", func() string {
			d, err := cast.ToDurationE("1m30s")
			must(err)
			return fmt.Sprint(cast.ToStringMapString(map[string]any{"a": 1, "b": true}), " ", cast.ToIntSlice([]any{1, "2", 3.0}), " ",
				d, " ", cast.ToStringSlice([]any{"x", 1, 2.5}), " ", cast.ToBool("true"), " ", cast.ToFloat64("1.5"), " ",
				cast.ToStringMap(map[any]any{"k": []int{1}}), " ", cast.ToInt64("0x1f"))
		}},
		{"go-toml", func() string {
			doc := "title = \"t\"\n[servers.alpha]\nhost = \"a\"\nports = [1, 2]\nroles = [\"x\"]\n[servers.beta]\nhost = \"b\"\nports = []\n" +
				"[[clients]]\nhost = \"c1\"\nports = [3]\n[[clients]]\nhost = \"c2\"\n[any]\nn = 7\nf = 1.5\nl = [1, \"two\"]\nsub = { k = true }\n"
			var d tmDoc
			must(toml.Unmarshal([]byte(doc), &d))
			out, err := toml.Marshal(d.Servers)
			must(err)
			return fmt.Sprintf("%s %v %v %v | %s", d.Title, d.Servers, d.Clients, d.Any, oneLine(string(out)))
		}},
		{"zapcore", func() string {
			enc := zapcore.NewJSONEncoder(zapcore.EncoderConfig{MessageKey: "msg", LevelKey: "level", EncodeLevel: zapcore.LowercaseLevelEncoder,
				EncodeDuration: zapcore.StringDurationEncoder})
			fields := []zapcore.Field{
				{Key: "r", Type: zapcore.ReflectType, Interface: zr{A: 1, B: []string{"x"}, M: map[string][2]int{"k": {1, 2}}}},
				{Key: "n", Type: zapcore.Int64Type, Integer: 7},
				{Key: "o", Type: zapcore.ObjectMarshalerType, Interface: zapcore.ObjectMarshalerFunc(func(e zapcore.ObjectEncoder) error {
					e.AddString("s", "v")
					return e.AddReflected("arr", [3]int{4, 5, 6})
				})},
				{Key: "d", Type: zapcore.DurationType, Integer: int64(1500 * time.Millisecond)},
			}
			buf, err := enc.EncodeEntry(zapcore.Entry{Level: zapcore.WarnLevel, Message: "hi"}, fields)
			must(err)
			return oneLine(buf.String())
		}},
		{"validator", func() string {
			v := validator.New(validator.WithRequiredStructEnabled())
			bad := vUser{Name: "ab", Email: "nope", Age: 200, Tags: []string{"ok", ""}, Scores: map[string]int{"": 1, "z": 0},
				Pairs: [][2]int{{1, 2}}}
			var errs []string
			if ve, ok := v.Struct(bad).(validator.ValidationErrors); ok {
				for _, e := range ve {
					errs = append(errs, e.Namespace()+":"+e.Tag())
				}
			}
			sort.Strings(errs)
			good := vUser{Name: "abc", Email: "a@b.example", Age: 3, Tags: []string{"t"}, Scores: map[string]int{"k": 2},
				Addr: &vAddr{City: "c", Zip: "12345"}}
			return fmt.Sprint(errs, " ", v.Struct(good) == nil, " ", v.Var("abc", "alpha") == nil, " ", v.Var("ab1", "alpha") != nil)
		}},
		{"go-spew", func() string {
			cfg := spew.ConfigState{Indent: " ", SortKeys: true, DisablePointerAddresses: true, DisableCapacities: true}
			x := &spT{A: 1, b: "hid", M: map[string][]int{"z": {3}, "a": {1, 2}}, q: [2]float32{1.5, 2}}
			x.P = x
			return oneLine(cfg.Sdump(x)) + " || " + cfg.Sprintf("%v %+v", []any{1, "s", nil}, map[int]string{2: "b", 1: "a"})
		}},
		{"objx", func() string {
			m := objx.MustFromJSON(`{"a":{"b":[{"c":3},{"c":4}]},"n":"x","l":[1,2,3]}`)
			m.Set("a.z", 5)
			return fmt.Sprint(m.Get("a.b[1].c").Float64(), " ", m.Get("n").Str(), " ", m.Has("a.z"), " ", m.Get("a.z").Int(), " ",
				len(m.Get("l").InterSlice()), " ", m.MustJSON())
		}},
		{"go-difflib", func() string {
			s, err := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{A: difflib.SplitLines("a\nb\nc\nd\n"), B: difflib.SplitLines("a\nB\nc\nd\ne\n"),
				FromFile: "x", ToFile: "y", Context: 1})
			must(err)
			return oneLine(s)
		}},
		{"apimachinery.conversion", func() string {
			eq := conversion.EqualitiesOrDie(func(a, b resource.Quantity) bool { return a.Cmp(b) == 0 })
			a := cvOuter{Name: "n", In: cvInner{Q: resource.MustParse("1Gi"), L: []int{1}}, M: map[string]*cvInner{"k": {Q: resource.MustParse("1000m")}}}
			b := cvOuter{Name: "n", In: cvInner{Q: resource.MustParse("1024Mi"), L: []int{1}}, M: map[string]*cvInner{"k": {Q: resource.MustParse("1")}}}
			c := b
			c.In.L = []int{2}
			var empty cvOuter
			deriv := eq.DeepDerivative(empty, a)
			conv := conversion.NewConverter(nil)
			must(conv.RegisterUntypedConversionFunc((*cvSrc)(nil), (*cvDst)(nil), func(x, y any, s conversion.Scope) error {
				src, dst := x.(*cvSrc), y.(*cvDst)
				dst.Y = strings.Join(src.S, ",")
				dst.N = src.X * 2
				return nil
			}))
			var dst cvDst
			must(conv.Convert(&cvSrc{X: 21, S: []string{"p", "q"}}, &dst, nil))
			return fmt.Sprint(eq.DeepEqual(a, b), " ", eq.DeepEqual(a, c), " ", deriv, " ", dst)
		}},
		{"apimachinery.schema+labels", func() string {
			gv, err := schema.ParseGroupVersion("apps/v1")
			must(err)
			gvr, gr := schema.ParseResourceArg("deployments.v1.apps")
			sel, err := labels.Parse("app=web,tier in (a,b),!x")
			must(err)
			return fmt.Sprint(gv.WithKind("Deployment").String(), " ", gvr, " ", gr, " ", sel.String(), " ",
				sel.Matches(labels.Set{"app": "web", "tier": "a"}), " ", sel.Matches(labels.Set{"app": "web", "tier": "a", "x": "1"}))
		}},
		{"apimachinery.resource", func() string {
			q := resource.MustParse("1536Mi")
			q.Add(resource.MustParse("512Mi"))
			m := resource.NewMilliQuantity(1500, resource.DecimalSI)
			j, err := q.MarshalJSON()
			must(err)
			var back resource.Quantity
			must(back.UnmarshalJSON([]byte(`"250m"`)))
			return fmt.Sprint(q.String(), " ", q.Value(), " ", m.String(), " ", m.MilliValue(), " ", string(j), " ", back.String(), " ",
				q.Cmp(resource.MustParse("2Gi")))
		}},
		{"apimachinery.util/json", func() string {
			var v any
			must(kjson.Unmarshal([]byte(`{"a":1,"b":[2,3.5],"c":{"d":9007199254740993}}`), &v))
			m := v.(map[string]any)
			return fmt.Sprintf("%T %v %T %v", m["a"], m["b"], m["c"].(map[string]any)["d"], m["c"])
		}},
		{"smd.value", func() string {
			s := &smdT{A: 1, B: []string{"x"}, M: map[string]int64{"k": 2}, P: &smdT{A: 3, M: map[string]int64{}}}
			rv, err := value.NewValueReflect(s)
			must(err)
			iv := value.NewValueInterface(map[string]any{"a": int64(1), "b": []any{"x"}, "m": map[string]any{"k": int64(2)},
				"p": map[string]any{"a": int64(3), "m": map[string]any{}}})
			am := rv.AsMap()
			av, _ := am.Get("a")
			bv, _ := am.Get("b")
			pv, _ := am.Get("p")
			// value.ToString walks a Go map unordered, so it is not printed; the nested map's length stands in.
			return fmt.Sprint(rv.IsMap(), " ", am.Length(), " ", av.AsInt(), " ", bv.AsList().Length(), " ", value.Equals(rv, iv), " ",
				value.Compare(rv, iv), " ", pv.AsMap().Length())
		}},
		{"sigs.k8s.io/json", func() string {
			var v any
			must(sjson.UnmarshalCaseSensitivePreserveInts([]byte(`{"name":"n","count":9007199254740993,"f":1.5,"l":[1,2]}`), &v))
			var t sjT
			strict, err := sjson.UnmarshalStrict([]byte(`{"name":"n","Count":2,"count":3,"extra":1}`), &t)
			must(err)
			m := v.(map[string]any)
			return fmt.Sprintf("%T %v %T %v %v %d", m["count"], m["count"], m["f"], m["l"], t, len(strict))
		}},
		{"json-iterator", func() string {
			api := jsoniter.ConfigCompatibleWithStandardLibrary
			x := jiT{ID: 1, Tags: []string{"a"}, Attrs: map[string]string{"z": "1", "a": "2"}, Inner: &jiT{ID: 2, Arr: [3]uint8{1, 2, 3}}}
			b, err := api.Marshal(x)
			must(err)
			var back jiT
			must(api.Unmarshal(b, &back))
			var anyv any
			must(api.Unmarshal(b, &anyv))
			return fmt.Sprintf("%s %v %v %v", b, back.Inner.Arr, back.Attrs, anyv.(map[string]any)["inner"])
		}},
		{"reflect2", func() string {
			obj := r2T{A: 1, B: "b"}
			st := reflect2.TypeOf(obj).(reflect2.StructType)
			fa := st.FieldByName("A")
			nv := 42
			fa.Set(&obj, &nv)
			fc := st.FieldByName("C")
			cs := []float64{1.5}
			fc.Set(&obj, &cs)
			mt := reflect2.TypeOf(map[string]int{}).(reflect2.MapType)
			mp := mt.MakeMap(0)
			k, val := "k", 7
			mt.SetIndex(mp, &k, &val)
			slt := reflect2.TypeOf([]int{}).(reflect2.SliceType)
			sp := slt.MakeSlice(2, 2)
			e := 9
			slt.SetIndex(sp, 1, &e)
			nb := reflect2.TypeOf(obj).New()
			return fmt.Sprint(obj, " ", *fa.Get(&obj).(*int), " ", *mp.(*map[string]int), " ", *sp.(*[]int), " ", *nb.(*r2T), " ",
				st.NumField(), " ", reflect2.TypeOf(obj).String())
		}},
		{"cbor", func() string {
			em, err := cbor.CanonicalEncOptions().EncMode()
			must(err)
			x := cbT{A: 1, B: "b", L: []uint16{300}, M: map[string]float64{"z": 0.5, "a": 1}, F: [2]bool{true, false}}
			b, err := em.Marshal(x)
			must(err)
			var back cbT
			must(cbor.Unmarshal(b, &back))
			var anyv any
			must(cbor.Unmarshal(b, &anyv))
			return fmt.Sprintf("%s %v %v", hex.EncodeToString(b), back, anyv)
		}},
		{"x/net/html", func() string {
			doc, err := html.Parse(strings.NewReader("<ul><li>a<li>b</ul><p class=x>t &amp; u"))
			must(err)
			var tags []string
			var walk func(*html.Node)
			walk = func(n *html.Node) {
				if n.Type == html.ElementNode {
					tags = append(tags, n.Data)
				}
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c)
				}
			}
			walk(doc)
			var buf bytes.Buffer
			must(html.Render(&buf, doc))
			return fmt.Sprint(tags, " ", buf.String())
		}},
		{"x/net/idna", func() string {
			a, err := idna.Lookup.ToASCII("Bücher.example")
			must(err)
			u, err := idna.Lookup.ToUnicode("xn--bcher-kva.example")
			must(err)
			_, bad := idna.Registration.ToASCII("a..b")
			return fmt.Sprint(a, " ", u, " ", bad != nil)
		}},
		{"x/sys/windows", func() string {
			s := windows.UTF16ToString(windows.StringToUTF16("héllo"))
			k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
			must(err)
			defer k.Close()
			pn, typ, err := k.GetStringValue("ProductName")
			must(err)
			return fmt.Sprint(s, " ", len(pn) > 0, " ", typ == registry.SZ, " ", windows.ERROR_FILE_NOT_FOUND.Error() != "")
		}},
	}
}

func main() {
	probes := probeList()
	if len(os.Args) < 2 {
		fmt.Println("usage: I9Class2Probe <case>|list")
		return
	}
	if os.Args[1] == "list" {
		for _, p := range probes {
			fmt.Println(p.name)
		}
		return
	}
	for _, p := range probes {
		if p.name == os.Args[1] {
			fmt.Println(p.name, p.run())
			return
		}
	}
	fmt.Println("unknown case", os.Args[1])
	os.Exit(3)
}
