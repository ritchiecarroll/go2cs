package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/tidwall/sjson"
)

type duration struct{ time.Duration }

func (d *duration) UnmarshalText(text []byte) (err error) {
	d.Duration, err = time.ParseDuration(string(text))
	return
}
func (d duration) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

type server struct {
	IP   string
	DC   string `toml:"data_center,omitempty"`
	Wait duration
}

type base struct{ Shared string }

type config struct {
	Title string
	Owner struct {
		Name string
		DOB  time.Time
		Bio  *string
	}
	DB struct {
		Ports   []uint16
		Max     int8 `toml:"connection_max"`
		Enabled bool
		Ratio   float64
	} `toml:"database"`
	Servers map[string]server
	Clients struct {
		Data  [][]any
		Hosts [2]string
	}
	Prim   toml.Primitive
	Points []struct{ X, Y int }
	Any    any
	Local  time.Time
	Skip   string `toml:"-"`
	base
	Embedded base
}

const doc = `
title = "TOML \u00e9 \"q\""
prim = {a = 1, b = [1, 2]}
any = {k = 1.5, l = [true, 1979-05-27]}
local = 1979-05-27T07:32:00
shared = "s"
points = [ { x = 1, y = 2 }, { x = 7 } ]
[owner]
name = 'Tom \n raw'
dob = 1979-05-27T07:32:00.5-08:00
[database]
ports = [ 8_001, 0x1F41, 0o17, 0b11 ]
connection_max = 100
enabled = true
ratio = -1e-3
[servers]
  [servers.alpha]
  ip = "127.0.0.1"
  data_center = "eqdc10"
  wait = "1h5m"
  [servers."beta x"]
  ip = """
multi \
   line"""
  wait = "3s"
[clients]
data = [ ["gamma", "delta"], [1, 2] ]
hosts = ["a", "b"]
[embedded]
shared = "e"
[extra.deep]
z = 1
`

func main() {
	var c config
	md, err := toml.Decode(doc, &c)
	fmt.Println(err)
	fmt.Printf("%q %q %v %v %+v\n", c.Title, c.Owner.Name, c.Owner.DOB, c.Owner.Bio, c.DB)
	fmt.Printf("%+v\n%v %v %v %v %v\n", c.Servers, c.Clients, c.Points, c.Any, c.Local.Format(time.RFC3339), c.Embedded)
	fmt.Println(c.Shared, md.Undecoded(), md.IsDefined("extra", "deep", "z"), md.Type("database", "ports"), md.Type("any"), len(md.Keys()), md.Keys()[:6])
	var prim struct {
		A int
		B []int
	}
	fmt.Println(md.PrimitiveDecode(c.Prim, &prim), prim)
	for _, bad := range []string{"a = ", "a = 1\na = 2", "[t]\n[t]", "x = 1979-13-01", "s = \"abc", "k = [1, 2", "a.b = 1\na = 2", "i = 9223372036854775808", "= 1", "n = 01", "u = \"\\x\"", "e = 1__0"} {
		var m map[string]any
		_, err := toml.Decode(bad, &m)
		var pe toml.ParseError
		if errors.As(err, &pe) {
			fmt.Println(pe.Position.Line, pe.Position.Start, pe.LastKey, pe.Message, "|", err)
			fmt.Println(pe.ErrorWithUsage())
		} else {
			fmt.Println(bad, m, err)
		}
	}
	for _, t := range []string{"connection_max = 300", "ports = [-1]", "enabled = 1", "ratio = \"x\""} {
		_, err := toml.Decode("[database]\n"+t, &c)
		fmt.Println(err)
	}
	enc := toml.NewEncoder(os.Stdout)
	enc.Indent = "  "
	c.Prim = toml.Primitive{}
	fmt.Println(enc.Encode(map[string]any{"z": 1, "a": map[string]any{"list": []any{1, 2}, "t": time.Unix(0, 0).UTC(), "nan": math.NaN(), "inf": math.Inf(-1), "f": 1.0, "s": "tab\t\"q\"\u0001"}, "servers": c.Servers, "points": c.Points, "inline": []map[string]int{{"b": 1, "a": 2}}}))
	fmt.Println(enc.Encode([]int{1}), enc.Encode(struct{ A []any }{[]any{nil}}), enc.Encode(struct{ C chan int }{make(chan int)}))
	var sb strings.Builder
	fmt.Println(toml.NewEncoder(&sb).Encode(struct {
		M map[string]string `toml:"m,omitempty"`
		Z int               `toml:"z,omitzero"`
		P *int
		B base `toml:",inline"`
	}{}), sb.String())
	v, err := sjson.Set(`{"name":{"last":"Anderson"},"l":[1,2]}`, "name.last", "Smith")
	fmt.Println(v, err)
	v, _ = sjson.Set(v, "l.-1", map[string]any{"b": 1, "a": nil})
	v, _ = sjson.Set(v, "new.0.x", 1.5)
	v, _ = sjson.Delete(v, "l.0")
	v, _ = sjson.SetRaw(v, "raw", `[true]`)
	fmt.Println(v)
}
