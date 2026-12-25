// dcx: excelize, go-git in memory, yq's library and casbin beside Go.
package main

import (
	"bytes"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	stringadapter "github.com/casbin/casbin/v2/persist/string-adapter"
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/mikefarah/yq/v4/pkg/yqlib"
	"github.com/xuri/excelize/v2"
	logging "gopkg.in/op/go-logging.v1"
)

func excel() {
	f := excelize.NewFile()
	defer f.Close()
	fmt.Println(f.SetCellValue("Sheet1", "A1", "name"), f.SetCellValue("Sheet1", "B2", 42), f.SetCellValue("Sheet1", "C3", 1.25), f.SetCellValue("Sheet1", "D4", true))
	fmt.Println(f.SetSheetRow("Sheet1", "A5", &[]any{1, 2, 3, "x"}), f.SetCellFormula("Sheet1", "E5", "=SUM(A5:C5)*2"))
	i, err := f.NewSheet("Data")
	fmt.Println(i, err, f.MergeCell("Data", "A1", "B2"), f.SetColWidth("Data", "A", "C", 20))
	st, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FF0000"}, NumFmt: 10})
	fmt.Println(st, err, f.SetCellStyle("Sheet1", "C3", "C3", st))
	v, err := f.CalcCellValue("Sheet1", "E5")
	fmt.Println(v, err)
	var buf bytes.Buffer
	n, err := f.WriteTo(&buf)
	fmt.Println(n > 4000, err)
	g, err := excelize.OpenReader(&buf)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer g.Close()
	rows, err := g.GetRows("Sheet1")
	fmt.Println(rows, err, g.GetSheetList())
	s, err := g.GetCellValue("Sheet1", "C3")
	fmt.Println(s, err)
	x, y, err := excelize.CellNameToCoordinates("AB12")
	fmt.Println(x, y, err)
	_, err = g.GetCellValue("Nope", "A1")
	fmt.Println(err)
}

func gitmem() {
	fs := memfs.New()
	r, err := git.Init(memory.NewStorage(), fs)
	fmt.Println(err)
	w, err := r.Worktree()
	fmt.Println(err)
	sig := &object.Signature{Name: "A", Email: "a@b.c", When: time.Date(2026, 12, 24, 1, 2, 3, 0, time.UTC)}
	for i, c := range []string{"one\n", "one\ntwo\n", "zero\none\ntwo\nthree\n"} {
		fmt.Println(util.WriteFile(fs, "dir/f.txt", []byte(c), 0o644))
		h, err := w.Add("dir/f.txt")
		fmt.Println(h, err)
		sig.When = sig.When.Add(time.Hour)
		id, err := w.Commit(fmt.Sprintf("commit %d", i), &git.CommitOptions{Author: sig, Committer: sig})
		fmt.Println(id, err)
	}
	st, err := w.Status()
	fmt.Println(st.IsClean(), err)
	it, err := r.Log(&git.LogOptions{})
	fmt.Println(err)
	var last *object.Commit
	err = it.ForEach(func(c *object.Commit) error {
		fmt.Println(c.Hash, strings.TrimSpace(c.Message), c.Author.When)
		if last != nil {
			p, err := c.Patch(last)
			if err != nil {
				return err
			}
			fmt.Println(p.String())
		}
		last = c
		return nil
	})
	fmt.Println(err)
	fmt.Println(last.String())
	head, err := r.Head()
	fmt.Println(head, err)
	fmt.Println(r.CreateTag("v1", head.Hash(), nil))
	fmt.Println(w.Checkout(&git.CheckoutOptions{Branch: plumbing.NewBranchReferenceName("dev"), Create: true}))
	refs, _ := r.References()
	names := []string{}
	refs.ForEach(func(ref *plumbing.Reference) error { names = append(names, ref.String()); return nil })
	sort.Strings(names)
	fmt.Println(names)
	f, err := fs.Open("dir/f.txt")
	if err == nil {
		b, _ := io.ReadAll(f)
		fmt.Printf("%q\n", b)
	}
	b, err := git.Blame(last, "dir/f.txt")
	fmt.Println(len(b.Lines), err)
}

func yq() {
	logging.SetLevel(logging.ERROR, "yq-lib")
	yqlib.InitExpressionParser()
	doc := "# head\na: 1 # one\nb:\n  - x: 1\n    y: [1, 2]\n  - x: 2\nc: {d: e}\nt: 2026-12-24\n"
	for _, e := range []string{".b[].x", ".a = 5 | .b[0].y += [3]", "del(.b)", ".b | map(select(.x > 1))", ".. | select(tag == \"!!int\")", ".c * {\"z\": 1}", "keys | sort", ".b[0].y | join(\"-\")",
		"with_entries(.key |= upcase)", ".a as $v | {\"r\": $v * 3}", ".nope // \"dflt\"", ".b[1", "to_entries | length"} {
		out, err := yqlib.NewStringEvaluator().Evaluate(e, doc, yqlib.NewYamlEncoder(yqlib.ConfiguredYamlPreferences), yqlib.NewYamlDecoder(yqlib.ConfiguredYamlPreferences))
		fmt.Printf("%s -> %v\n%s\n", e, err, out)
	}
}

func rbac() {
	m, err := model.NewModelFromString("[request_definition]\nr = sub, obj, act\n[policy_definition]\np = sub, obj, act\n[role_definition]\ng = _, _\n[policy_effect]\ne = some(where (p.eft == allow))\n[matchers]\nm = g(r.sub, p.sub) && keyMatch(r.obj, p.obj) && r.act == p.act\n")
	fmt.Println(err)
	e, err := casbin.NewEnforcer(m, stringadapter.NewAdapter("p, admin, /x/*, write\np, bob, /y, read\ng, alice, admin"))
	fmt.Println(err)
	for _, q := range [][]any{{"alice", "/x/1", "write"}, {"bob", "/y", "read"}, {"bob", "/x/1", "write"}, {"alice", "/y", "read"}} {
		ok, why, err := e.EnforceEx(q...)
		fmt.Println(q, ok, why, err)
	}
	fmt.Println(e.GetImplicitPermissionsForUser("alice"))
	fmt.Println(e.AddPolicy("carol", "/z", "read"))
	fmt.Println(e.Enforce("carol", "/z", "read"))
	_, err = e.Enforce("a")
	fmt.Println(err)
}

func main() { excel(); gitmem(); yq(); rbac() }
