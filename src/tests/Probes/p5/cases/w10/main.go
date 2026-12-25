package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/blevesearch/vellum"
	"github.com/blevesearch/vellum/levenshtein"
	"github.com/cockroachdb/apd/v3"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
	"github.com/shopspring/decimal"
	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/filter"
	"github.com/syndtr/goleveldb/leveldb/opt"
	"github.com/syndtr/goleveldb/leveldb/util"
	"github.com/tidwall/buntdb"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
	ctyjson "github.com/zclconf/go-cty/cty/json"
)

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", strings.SplitN(fmt.Sprint(r), "\n", 2)[0])
		}
	}()
	f()
}

type svc struct {
	Kind string            `hcl:"kind,label"`
	Name string            `hcl:"name,label"`
	Port int               `hcl:"port"`
	Tags []string          `hcl:"tags,optional"`
	Env  map[string]string `hcl:"env,optional"`
}
type conf struct {
	Region string `hcl:"region"`
	N      *int   `hcl:"n"`
	Svcs   []svc  `hcl:"service,block"`
}

func main() {
	try("hcl", func() {
		p := hclparse.NewParser()
		f, d := p.ParseHCL([]byte("region = upper(\"eu-${zone}\")\nn = 3 * 4 - (zone == \"a\" ? 1 : 2)\nservice \"web\" \"x\" {\n  port = 80 + 1\n  tags = [for t in [\"a\",\"b\"] : \"${t}!\" if t != \"a\"]\n  env = { A = \"1\", (zone) = \"z\" }\n}\n"), "t.hcl")
		fmt.Println(d.HasErrors())
		ctx := &hcl.EvalContext{Variables: map[string]cty.Value{"zone": cty.StringVal("a")}, Functions: map[string]function.Function{"upper": stdlib.UpperFunc}}
		var c conf
		d = gohcl.DecodeBody(f.Body, ctx, &c)
		fmt.Println(d.HasErrors(), c.Region, *c.N, c.Svcs)
		_, d = p.ParseHCL([]byte("a = [1,\nb {"), "bad.hcl")
		fmt.Println(d.Error())
		w := hclwrite.NewEmptyFile()
		w.Body().SetAttributeValue("k", cty.ObjectVal(map[string]cty.Value{"z": cty.NumberFloatVal(1.5), "y": cty.ListVal([]cty.Value{cty.True})}))
		gohcl.EncodeIntoBody(&c, w.Body())
		fmt.Println(string(w.Bytes()))
		v := cty.TupleVal([]cty.Value{cty.StringVal("a"), cty.NullVal(cty.Number), cty.SetVal([]cty.Value{cty.NumberIntVal(2), cty.NumberIntVal(1), cty.NumberIntVal(2)})})
		b, err := ctyjson.Marshal(v, v.Type())
		fmt.Println(string(b), err, v.GoString(), v.Type().FriendlyName())
		u, err := ctyjson.Unmarshal(b, v.Type())
		fmt.Println(err, u.RawEquals(v))
	})
	try("leveldb", func() {
		dir, _ := os.MkdirTemp("", "ldb")
		defer os.RemoveAll(dir)
		db, err := leveldb.OpenFile(dir, &opt.Options{Filter: filter.NewBloomFilter(10), WriteBuffer: 64 << 10})
		fmt.Println(err)
		for i := 0; i < 5000; i++ {
			if err := db.Put([]byte(fmt.Sprintf("k%05d", i)), bytes.Repeat([]byte{byte(i)}, 50), nil); err != nil {
				fmt.Println(err)
			}
		}
		b := new(leveldb.Batch)
		b.Delete([]byte("k00003"))
		b.Put([]byte("k00004"), []byte("new"))
		fmt.Println(db.Write(b, nil), db.CompactRange(util.Range{}))
		_, err = db.Get([]byte("k00003"), nil)
		v, err2 := db.Get([]byte("k00004"), nil)
		fmt.Println(err, string(v), err2)
		it := db.NewIterator(util.BytesPrefix([]byte("k0001")), nil)
		n := 0
		for it.Next() {
			n += len(it.Value())
		}
		it.Release()
		fmt.Println(n, it.Error(), db.Close())
		db, err = leveldb.OpenFile(dir, nil)
		s, _ := db.GetSnapshot()
		ok, err2 := s.Has([]byte("k04999"), nil)
		fmt.Println(err, ok, err2)
		s.Release()
		db.Close()
	})
	try("bunt", func() {
		db, err := buntdb.Open(":memory:")
		fmt.Println(err, db.CreateIndex("age", "*", buntdb.IndexJSON("age")))
		db.Update(func(tx *buntdb.Tx) error {
			tx.Set("1", `{"age":38}`, nil)
			tx.Set("2", `{"age":21.5}`, &buntdb.SetOptions{Expires: true, TTL: time.Hour})
			tx.Set("3", `{"age":52}`, nil)
			return nil
		})
		db.View(func(tx *buntdb.Tx) error {
			return tx.AscendGreaterOrEqual("age", `{"age":30}`, func(k, v string) bool { fmt.Println(k, v); return true })
		})
		db.Close()
	})
	try("decimal", func() {
		a, _ := decimal.NewFromString("123456789.987654321")
		b := decimal.NewFromFloat(3.1)
		fmt.Println(a.Mul(b), a.Div(b), a.DivRound(b, 4), a.Round(-3), a.Cmp(b), a.StringFixedBank(2), b.Pow(decimal.NewFromInt(5)))
		x, y, z := apd.New(1, 0), apd.New(7, 0), new(apd.Decimal)
		c := apd.BaseContext.WithPrecision(40)
		cond, err := c.Quo(z, x, y)
		fmt.Println(z, cond, err)
		cond, err = c.Sqrt(z, y)
		fmt.Println(z, cond, err)
		_, err = c.Exp(z, x)
		fmt.Printf("%s %v %.5f\n", z, err, z)
	})
	try("pgx", func() {
		m := pgtype.NewMap()
		for _, v := range []any{int32(5), "héé", []int32{1, 2}, time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), 1.5, true, []string{"a,b", `q"`}, map[string]int{"j": 1}} {
			t, ok := m.TypeForValue(v)
			if !ok {
				t, _ = m.TypeForName("jsonb")
			}
			for _, f := range []int16{0, 1} {
				b, err := m.Encode(t.OID, f, v, nil)
				fmt.Printf("%s %d %q %v\n", t.Name, f, b, err)
			}
		}
		var is []int64
		fmt.Println(m.Scan(pgtype.Int4ArrayOID, 0, []byte("{1,2,-3}"), &is), is)
		var n pgtype.Numeric
		fmt.Println(n.Scan("12.340"), n.Int, n.Exp)
		var buf bytes.Buffer
		fe := pgproto3.NewFrontend(&buf, &buf)
		fe.Send(&pgproto3.Parse{Name: "s", Query: "select $1", ParameterOIDs: []uint32{23}})
		fe.Send(&pgproto3.Sync{})
		fmt.Println(fe.Flush(), buf.Len())
		be := pgproto3.NewBackend(&buf, &buf)
		msg, err := be.Receive()
		fmt.Printf("%T %+v %v\n", msg, msg, err)
	})
	try("prom", func() {
		r := prometheus.NewRegistry()
		c := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "c_total", Help: "h"}, []string{"a"})
		h := prometheus.NewHistogram(prometheus.HistogramOpts{Name: "h", Help: "hh", Buckets: []float64{1, 2.5}})
		g := prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "g", Help: "gg"}, func() float64 { return 4.25 })
		s := prometheus.NewSummary(prometheus.SummaryOpts{Name: "s", Help: "ss", Objectives: map[float64]float64{0.5: 0.05}})
		r.MustRegister(c, h, g, s)
		c.WithLabelValues("x").Add(3)
		c.With(prometheus.Labels{"a": "y"}).Inc()
		for i := 0; i < 5; i++ {
			h.Observe(float64(i))
			s.Observe(float64(i))
		}
		fmt.Println(r.Register(c))
		ms, err := r.Gather()
		var b bytes.Buffer
		for _, m := range ms {
			expfmt.MetricFamilyToText(&b, m)
		}
		fmt.Println(b.String(), err)
	})
	try("vellum", func() {
		var b bytes.Buffer
		w, err := vellum.New(&b, nil)
		fmt.Println(err)
		for i, k := range []string{"apple", "apply", "bat", "cat", "catalog"} {
			fmt.Println(w.Insert([]byte(k), uint64(i*10)))
		}
		fmt.Println(w.Close(), b.Len())
		f, err := vellum.Load(b.Bytes())
		v, ok, err2 := f.Get([]byte("cat"))
		fmt.Println(err, v, ok, err2, f.Len())
		lb, err := levenshtein.NewLevenshteinAutomatonBuilder(1, false)
		fmt.Println(err)
		dfa, err := lb.BuildDfa("appls", 1)
		it, err2 := f.Search(dfa, nil, nil)
		for fmt.Println(err, err2); err2 == nil; err2 = it.Next() {
			k, v := it.Current()
			fmt.Println(string(k), v)
		}
	})
	_ = context.Background
}
