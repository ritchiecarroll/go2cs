package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsimple"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
	ctyjson "github.com/zclconf/go-cty/cty/json"
)

type Config struct {
	IOMode  string        `hcl:"io_mode"`
	Service ServiceConfig `hcl:"service,block"`
	Opt     *int          `hcl:"opt"`
	Rest    hcl.Body      `hcl:",remain"`
}

type ServiceConfig struct {
	Protocol   string            `hcl:"protocol,label"`
	Type       string            `hcl:"type,label"`
	ListenAddr string            `hcl:"listen_addr"`
	Processes  []ProcessConfig   `hcl:"process,block"`
	Env        map[string]string `hcl:"env,optional"`
}

type ProcessConfig struct {
	Type    string   `hcl:"type,label"`
	Command []string `hcl:"command"`
}

const src = `
io_mode = "async"
service "http" "web_proxy" {
  listen_addr = "127.0.0.1:${8000 + port}"
  env = { A = "x", "B-${port}" = upper("y") }
  process "main" {
    command = ["/usr/local/bin/awesome-app", "server"]
  }
  process "mgmt" {
    command = [for s in ["a", "b", "c"] : "${s}!" if s != "b"]
  }
}
extra "e" { k = 1 }
`

func main() {
	ctx := &hcl.EvalContext{Variables: map[string]cty.Value{"port": cty.NumberIntVal(80), "m": cty.ObjectVal(map[string]cty.Value{"l": cty.ListVal([]cty.Value{cty.StringVal("p"), cty.StringVal("q")}), "n": cty.NullVal(cty.String)}), "u": cty.UnknownVal(cty.Number)}, Functions: map[string]function.Function{"upper": stdlib.UpperFunc, "max": stdlib.MaxFunc, "fmt": stdlib.FormatFunc, "jsonencode": stdlib.JSONEncodeFunc}}
	var c Config
	err := hclsimple.Decode("config.hcl", []byte(src), ctx, &c)
	fmt.Println(err, c.IOMode, c.Service, c.Opt == nil)
	for _, bad := range []string{"io_mode = ", "io_mode = 1\nio_mode = 2", "io_mode = \"a\"", "x = unknownvar", "service {", "io_mode = \"${\"", "a = 1 +* 2"} {
		p := hclparse.NewParser()
		f, diags := p.ParseHCL([]byte(bad), "bad.hcl")
		if !diags.HasErrors() {
			diags = gohcl.DecodeBody(f.Body, ctx, &Config{})
		}
		w := hcl.NewDiagnosticTextWriter(os.Stdout, p.Files(), 78, false)
		w.WriteDiagnostics(diags)
	}
	for _, e := range []string{`1 + 2 * 3 - 4 / 8 % 3`, `m.l[1]`, `m.l[*]`, `m.n == null ? "none" : "some"`, `{for i, v in m.l : v => i}`, `[for v in m.l : v]...`, `"a${1.5}b%{ if true }yes%{ else }no%{ endif }"`, `max(3, port, 7.25)`, `fmt("%05.2f|%q|%v", 3.14159, "x", [1])`, `jsonencode({b = [true, null], a = 1e3})`, `!(1 >= 2) && "a" != "b"`, `u + 1`, `-port`, "<<EOT\n  a\n   b\nEOT\n", "<<-EOT\n  a\n   b\n  EOT\n", `m.nope`, `m.l[7]`, `"x" + 1`, `max("a")`, `nofunc()`, `0.1 + 0.2`, `1 / 3`, `99999999999999999999 * 10`, `[1, "a", true][2]`, `m.l.0`} {
		x, diags := hclsyntax.ParseExpression([]byte(e), "e.hcl", hcl.InitialPos)
		if diags.HasErrors() {
			fmt.Println(e, "PARSE", diags)
			continue
		}
		v, diags := x.Value(ctx)
		fmt.Printf("%s => %#v %v vars=%d\n", strings.ReplaceAll(e, "\n", "\\n"), v, diags, len(x.Variables()))
	}
	f := hclwrite.NewEmptyFile()
	b := f.Body()
	b.SetAttributeValue("string", cty.StringVal("ba\"r${x}\n"))
	b.AppendNewline()
	fb := b.AppendNewBlock("foo", []string{"a b", "c"}).Body()
	fb.SetAttributeValue("obj", cty.ObjectVal(map[string]cty.Value{"foo": cty.ListVal([]cty.Value{cty.NumberFloatVal(1.5)}), "z y": cty.True}))
	fb.SetAttributeTraversal("ref", hcl.Traversal{hcl.TraverseRoot{Name: "env"}, hcl.TraverseAttr{Name: "PATH"}, hcl.TraverseIndex{Key: cty.NumberIntVal(1)}})
	gohcl.EncodeIntoBody(&ProcessConfig{"t", []string{"x"}}, b)
	fmt.Printf("%s\n%s", f.Bytes(), hclwrite.Format([]byte("a=1\nlonger   =   [1,2 ,3]\nb{\nc=\"x\" # k\n}\n")))
	wf, _ := hclwrite.ParseConfig([]byte(src), "", hcl.InitialPos)
	wf.Body().SetAttributeValue("io_mode", cty.StringVal("sync"))
	wf.Body().FirstMatchingBlock("service", []string{"http", "web_proxy"}).Body().RemoveAttribute("env")
	fmt.Printf("%s", wf.Bytes())
	t, err := ctyjson.ImpliedType([]byte(`{"a":[1,"x"],"b":{"c":null}}`))
	fmt.Println(t.GoString(), err, t.FriendlyName())
	v, err := ctyjson.Unmarshal([]byte(`{"a":[1,"x"],"b":{"c":null}}`), t)
	j, _ := ctyjson.Marshal(v, t)
	fmt.Println(string(j), err, v.Equals(v).True(), v.Hash() != 0)
}
