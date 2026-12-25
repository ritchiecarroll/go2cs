package main

import (
	"fmt"
	"sort"
	"time"

	"github.com/cockroachdb/apd/v3"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/robfig/cron/v3"
	"github.com/samber/lo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func try(name string, f func() error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s PANIC %v\n", name, r)
		}
	}()
	fmt.Printf("== %s\n", name)
	if err := f(); err != nil {
		fmt.Printf("%s error: %v\n", name, err)
	}
}

type Rec struct {
	ID bson.ObjectID      `bson:"_id"`
	N  int32              `bson:"n,omitempty"`
	M  map[string]any     `bson:"m"`
	T  time.Time          `bson:"t"`
	In struct{ A []byte } `bson:",inline"`
	P  *float64
}

func main() {
	try("go-git", func() error {
		fs := memfs.New()
		r, err := git.Init(memory.NewStorage(), fs)
		if err != nil {
			return err
		}
		w, _ := r.Worktree()
		sig := &object.Signature{Name: "n", Email: "e@x", When: time.Unix(1700000000, 0).UTC()}
		for i := 0; i < 3; i++ {
			f, _ := fs.Create("a.txt")
			fmt.Fprintf(f, "line\nv%d\nend\n", i)
			f.Close()
			w.Add("a.txt")
			h, err := w.Commit(fmt.Sprintf("c%d", i), &git.CommitOptions{Author: sig})
			fmt.Println(h, err)
		}
		it, err := r.Log(&git.LogOptions{})
		if err != nil {
			return err
		}
		return it.ForEach(func(c *object.Commit) error {
			if p, err := c.Parent(0); err == nil {
				pt, err := p.Patch(c)
				fmt.Println(c.Message, err)
				fmt.Println(pt)
			}
			return nil
		})
	})
	try("bson", func() error {
		id, _ := bson.ObjectIDFromHex("507f1f77bcf86cd799439011")
		f := 2.5
		in := Rec{ID: id, M: map[string]any{"a": int64(5)}, T: time.Unix(100, 5e6).UTC(), P: &f}
		in.In.A = []byte{1, 2}
		b, err := bson.Marshal(in)
		fmt.Printf("%x %v\n", b, err)
		var out Rec
		err = bson.Unmarshal(b, &out)
		fmt.Println(out.ID, out.M, out.T.UTC(), out.In, *out.P)
		j, _ := bson.MarshalExtJSON(bson.D{{Key: "x", Value: bson.A{1, "b", nil}}, {Key: "re", Value: bson.Regex{Pattern: "a", Options: "i"}}}, true, false)
		fmt.Println(string(j))
		return err
	})
	try("pgtype", func() error {
		m := pgtype.NewMap()
		b, err := m.Encode(pgtype.NumericOID, pgtype.TextFormatCode, "12.340", nil)
		fmt.Println(string(b), err)
		var a []int32
		err = m.Scan(pgtype.Int4ArrayOID, pgtype.TextFormatCode, []byte("{1,2,3}"), &a)
		fmt.Println(a, err)
		b, err = m.Encode(pgtype.Int8ArrayOID, pgtype.BinaryFormatCode, []int64{1, -1}, nil)
		fmt.Printf("%x %v\n", b, err)
		var iv pgtype.Interval
		err = m.Scan(pgtype.IntervalOID, pgtype.TextFormatCode, []byte("1 year 2 mons 3 days 04:05:06.7"), &iv)
		fmt.Println(iv, err)
		var js map[string]any
		return m.Scan(pgtype.JSONBOID, pgtype.TextFormatCode, []byte(`{"a":1}`), &js)
	})
	try("openapi", func() error {
		d, err := openapi3.NewLoader().LoadFromData([]byte("openapi: 3.0.0\ninfo: {title: t, version: '1'}\npaths:\n  /a/{id}:\n    get:\n      parameters: [{name: id, in: path, required: true, schema: {type: integer, minimum: 3}}]\n      responses: {'200': {description: ok}}\n"))
		if err != nil {
			return err
		}
		sc := d.Paths.Find("/a/{id}").Get.Parameters[0].Value.Schema.Value
		fmt.Println(sc.VisitJSON(5.0), sc.VisitJSON(1.0))
		b, err := d.MarshalJSON()
		fmt.Println(string(b))
		return err
	})
	try("apd", func() error {
		c := apd.BaseContext.WithPrecision(30)
		var r apd.Decimal
		_, err := c.Sqrt(&r, apd.New(2, 0))
		fmt.Println(&r)
		_, err = c.Exp(&r, apd.New(15, -1))
		fmt.Println(&r)
		return err
	})
	try("cron", func() error {
		s, err := cron.ParseStandard("*/15 3 * * MON-FRI")
		t := time.Date(2026, 1, 2, 3, 40, 0, 0, time.UTC)
		for i := 0; i < 3; i++ {
			t = s.Next(t)
			fmt.Println(t)
		}
		_, e := cron.ParseStandard("61 * * * *")
		fmt.Println(e)
		return err
	})
	try("lo", func() error {
		g := lo.GroupBy([]int{1, 2, 3, 4, 5}, func(i int) string { return lo.Ternary(i%2 == 0, "e", "o") })
		k := lo.Keys(g)
		sort.Strings(k)
		fmt.Println(k, g["o"], lo.Chunk([]int{1, 2, 3}, 2), lo.Uniq([]string{"a", "a"}), lo.Zip2([]int{1}, []string{"q"}))
		return nil
	})
}
