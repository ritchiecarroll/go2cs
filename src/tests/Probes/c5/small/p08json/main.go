package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"strings"
	"time"
)

type Shape interface{ Area() float64 }
type Circle struct {
	R float64 `json:"r"`
}
type Square struct {
	S float64 `json:"s"`
}

func (c Circle) Area() float64 { return c.R * c.R * 3 }
func (s Square) Area() float64 { return s.S * s.S }

type Envelope struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}
type Drawing struct {
	Shapes []Shape
}

func (d Drawing) MarshalJSON() ([]byte, error) {
	var out []Envelope
	for _, s := range d.Shapes {
		b, err := json.Marshal(s)
		if err != nil {
			return nil, err
		}
		out = append(out, Envelope{strings.ToLower(fmt.Sprintf("%T", s)[5:]), b})
	}
	return json.Marshal(out)
}
func (d *Drawing) UnmarshalJSON(b []byte) error {
	var envs []Envelope
	if err := json.Unmarshal(b, &envs); err != nil {
		return err
	}
	for _, e := range envs {
		switch e.Type {
		case "circle":
			var c Circle
			if err := json.Unmarshal(e.Data, &c); err != nil {
				return fmt.Errorf("circle: %w", err)
			}
			d.Shapes = append(d.Shapes, c)
		case "square":
			s := &Square{}
			if err := json.Unmarshal(e.Data, s); err != nil {
				return err
			}
			d.Shapes = append(d.Shapes, *s)
		default:
			return fmt.Errorf("unknown shape %q", e.Type)
		}
	}
	return nil
}

type Date struct{ T time.Time }

func (d Date) MarshalText() ([]byte, error) { return []byte(d.T.Format(time.DateOnly)), nil }
func (d *Date) UnmarshalText(b []byte) (err error) {
	d.T, err = time.Parse(time.DateOnly, string(b))
	return
}

type Config struct {
	Name    string            `json:"name" xml:"name,attr"`
	Ports   []int             `json:"ports" xml:"port"`
	Env     map[string]string `json:"env" xml:"-"`
	Started Date              `json:"started" xml:"-"`
	Nested  struct {
		Deep *struct {
			X, Y int
		} `json:"deep"`
		List [2]bool
	} `json:"nested" xml:"-"`
	Opt    *string  `json:"opt" xml:"opt,omitempty"`
	Ratio  float32  `json:"ratio,omitempty" xml:"ratio"`
	Any    any      `json:"any" xml:"-"`
	Blob   []byte   `json:"blob" xml:"-"`
	hidden int
}
type People struct {
	XMLName xml.Name `xml:"people"`
	Person  []struct {
		ID    int    `xml:"id,attr"`
		Name  string `xml:"name"`
		Email string `xml:"contact>email"`
	} `xml:"person"`
}

func main() {
	d := Drawing{[]Shape{Circle{1}, Square{2}}}
	b, err := json.Marshal(d)
	fmt.Println(string(b), err)
	var d2 Drawing
	fmt.Println(json.Unmarshal(b, &d2), d2, d2.Shapes[1].Area(), d2.Shapes[0] == d.Shapes[0])
	fmt.Println(json.Unmarshal([]byte(`[{"type":"hex"}]`), &d2))
	fmt.Println(json.Unmarshal([]byte(`[{"type":"circle","data":{"r":"x"}}]`), &d2))
	src := `{"name":"svc","ports":[80,443],"env":{"B":"2","A":"1"},"started":"2024-03-04","nested":{"deep":{"X":1,"y":2},"List":[true]},"opt":"o","ratio":0.1,"any":{"k":[1,"s",null,true,{"z":1.5}]},"blob":"aGk=","extra":1}`
	var c Config
	if err := json.Unmarshal([]byte(src), &c); err != nil {
		fmt.Println("ERR", err)
		os.Exit(1)
	}
	fmt.Println(c.Name, c.Ports, c.Env, c.Started, *c.Nested.Deep, c.Nested.List, *c.Opt, c.Ratio, c.Any, string(c.Blob), c.hidden)
	m := c.Any.(map[string]any)
	for i, v := range m["k"].([]any) {
		switch v := v.(type) {
		case float64:
			fmt.Print(i, " num ", v+1, "; ")
		case string:
			fmt.Print(i, " str ", v+"!", "; ")
		case bool, nil:
			fmt.Print(i, " ", v, "; ")
		case map[string]any:
			fmt.Print(i, " map ", v["z"], "; ")
		}
	}
	fmt.Println()
	c.Opt, c.Ports = nil, nil
	out, err := json.MarshalIndent(c, ">", "\t")
	fmt.Println(string(out), err)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	fmt.Println(enc.Encode(map[string]any{"html": "<b>", "n": 1e6, "f": 1.0, "i": int64(1) << 60, "u": []uint8("x"), "d": time.Second, "nil": []int(nil), "e": []int{}, "m": map[int]string{2: "b", 1: "a"}}), buf.String())
	for _, bad := range []string{`{"name": 5}`, `{"ports": ["a"]}`, `{"started":"x"}`, `{"name":"a",}`, `{`, `nul`, `{"nested":{"deep":{"X":1.5}}}`, `{"ports":[99999999999999999999]}`} {
		var c Config
		err := json.Unmarshal([]byte(bad), &c)
		fmt.Printf("%T %v\n", err, err)
	}
	_, err = json.Marshal(map[string]any{"c": make(chan int)})
	fmt.Println(err)
	_, err = json.Marshal(struct{ F func() }{})
	fmt.Println(err)
	xb, err := xml.MarshalIndent(Config{Name: "a<b", Ports: []int{1, 2}, Ratio: 0.5}, "", "  ")
	fmt.Println(string(xb), err)
	var ps People
	err = xml.Unmarshal([]byte(`<people><person id="7"><name>Ann</name><contact><email>a@x</email></contact></person><person id="8"><name>B &amp; C</name></person></people>`), &ps)
	fmt.Println(ps.Person, ps.XMLName.Local, err)
	fmt.Println(json.Valid([]byte(`{"a":1}`)), json.Valid([]byte(`{a:1}`)))
	dec := json.NewDecoder(strings.NewReader(`{"a":[1,2,{"b":3}]}`))
	dec.UseNumber()
	for {
		t, err := dec.Token()
		if err != nil {
			fmt.Println(err)
			break
		}
		fmt.Printf("%T:%v ", t, t)
	}
}
