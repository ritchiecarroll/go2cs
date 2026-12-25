package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"text/template"
)

type Base struct {
	ID   int    `json:"id"`
	Kind string `json:"kind,omitempty"`
}

type Tags []string

type Item struct {
	Base
	Name    string            `json:"name"`
	Price   float64           `json:"price,string"`
	Ptr     *Base             `json:"ptr"`
	Any     any               `json:"any"`
	Tags    Tags              `json:"tags,omitempty"`
	Attrs   map[string]string `json:"attrs"`
	skip    int
	Ignored string `json:"-"`
	Raw     json.RawMessage `json:"raw"`
}

func (i Item) Label() string        { return strings.ToUpper(i.Name) }
func (i *Item) Bump(n int) int      { i.ID += n; return i.ID }
func (b Base) Describe() string     { return fmt.Sprintf("base#%d", b.ID) }

type Shape interface{ Area() float64 }
type Sq struct{ S float64 }

func (s Sq) Area() float64 { return s.S * s.S }

type Holder struct {
	Shape
	Note string
}

func main() {
	it := Item{Base: Base{1, "k"}, Name: "widget", Price: 9.5, Ptr: &Base{2, ""}, Any: map[string]any{"x": 1.5, "y": []any{"a", true}},
		Tags: Tags{"a", "b"}, Attrs: map[string]string{"z": "1", "a": "2"}, skip: 3, Ignored: "no", Raw: json.RawMessage(`{"r":1}`)}

	t := reflect.TypeOf(it)
	fmt.Println(t.Name(), t.Kind(), t.NumField(), t.NumMethod(), reflect.PointerTo(t).NumMethod())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		fmt.Printf("  %s %s anon=%v exported=%v tag=%q index=%v\n", f.Name, f.Type, f.Anonymous, f.IsExported(), f.Tag.Get("json"), f.Index)
	}
	for i := 0; i < reflect.PointerTo(t).NumMethod(); i++ {
		m := reflect.PointerTo(t).Method(i)
		fmt.Printf("  method %s %s\n", m.Name, m.Type)
	}
	v := reflect.ValueOf(&it).Elem()
	v.FieldByName("Name").SetString("gadget")
	v.FieldByName("ID").SetInt(10)
	fmt.Println(it.Name, it.ID, v.FieldByName("skip").CanSet(), v.FieldByName("Any").Elem().Kind(), v.FieldByName("Ptr").Elem().Field(0).Int())
	out := v.Addr().MethodByName("Bump").Call([]reflect.Value{reflect.ValueOf(5)})
	fmt.Println(out[0].Int(), it.ID, v.MethodByName("Label").Call(nil)[0], v.MethodByName("Describe").Call(nil)[0])
	sf, ok := t.FieldByName("Kind")
	fmt.Println(sf.Index, ok, reflect.DeepEqual(it.Tags, Tags{"a", "b"}), reflect.DeepEqual(it, it))
	var sh Shape = Sq{3}
	fmt.Println(reflect.TypeOf(&sh).Elem().Kind(), reflect.ValueOf(sh).Type(), reflect.TypeOf(Holder{}).Field(0).Type.Kind(), reflect.ValueOf(Holder{Sq{2}, ""}).Field(0).Elem().Type())

	b, err := json.Marshal(it)
	fmt.Println(string(b), err)
	bi, _ := json.MarshalIndent(Holder{Sq{2}, "n"}, "", "  ")
	fmt.Println(string(bi))
	var back Item
	err = json.Unmarshal(b, &back)
	fmt.Printf("%v %+v %v %v %T %v\n", err, back.Base, back.Ptr != nil && back.Ptr.ID == 2, back.Price, back.Any, string(back.Raw))
	var generic map[string]any
	_ = json.Unmarshal(b, &generic)
	keys := make([]string, 0)
	for k := range generic {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println(keys, generic["id"], fmt.Sprintf("%T", generic["id"]))
	var bad Item
	err = json.Unmarshal([]byte(`{"id":"x"}`), &bad)
	fmt.Println(err)
	err = json.Unmarshal([]byte(`{"id":1,`), &bad)
	fmt.Println(err)
	d := json.NewDecoder(strings.NewReader(`{"id":1,"extra":2}`))
	d.DisallowUnknownFields()
	fmt.Println(d.Decode(&bad))

	tmpl := template.Must(template.New("t").Funcs(template.FuncMap{"up": strings.ToUpper}).Parse(
		`{{.Name}} {{.ID}} {{.Base.Kind}} {{.Label}} {{.Describe}} {{with .Ptr}}ptr={{.ID}}{{end}} {{range $i, $t := .Tags}}[{{$i}}:{{$t}}]{{end}} {{range $k, $v := .Attrs}}{{$k}}={{$v}};{{end}} {{index .Attrs "z"}} {{.Any}} {{up .Name}} {{printf "%05.1f" .Price}} {{if and .Tags (gt .ID 3)}}big{{else}}small{{end}} {{len .Tags}}
`))
	if err := tmpl.Execute(os.Stdout, it); err != nil {
		fmt.Println("exec:", err)
	}
	h := template.Must(template.New("h").Parse("{{.Area}} {{.Note}} {{.Shape.Area}}\n"))
	fmt.Println(h.Execute(os.Stdout, Holder{Sq{2}, "note"}))
	e := template.Must(template.New("e").Parse("{{.Missing}}\n"))
	fmt.Println(e.Execute(os.Stdout, it))
	fmt.Println(template.Must(template.New("n").Parse("{{.Ptr.ID}}\n")).Execute(os.Stdout, Item{}))
}
