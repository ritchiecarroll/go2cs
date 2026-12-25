package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"gopkg.in/yaml.v3"
)

const doc = "# Title {#top}\n\nSome *text* with `code`, a [link](http://x.y \"t\") and ~~old~~.\n\n| a | b |\n|---|:-:|\n| 1 | 2 |\n\n- [x] done\n- [ ] open\n  1. one\n  2. two\n\n> quote\n> more\n\n```go\nfunc main() {}\n```\n\nTerm\n: Definition\n\nNote[^1] and www.example.com.\n\n[^1]: The note.\n\n<div>raw</div>\n\n***\n"

func main() {
	md := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.DefinitionList, extension.Footnote, extension.Typographer), goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithAttribute()))
	var b bytes.Buffer
	if err := md.Convert([]byte(doc), &b); err != nil {
		panic(err)
	}
	fmt.Print(b.String())
	big := strings.Repeat(doc, 40)
	b.Reset()
	fmt.Println(md.Convert([]byte(big), &b), b.Len())
	fmt.Printf("%x\n", sha256.Sum256(b.Bytes()))

	var n yaml.Node
	src := "a: &x [1, 2.5, true, null, 'q']\nb: *x\nc:\n  - {d: |\n   line\n  }\n"
	fmt.Println(yaml.Unmarshal([]byte(src), &n))
	var v map[string]any
	fmt.Println(yaml.Unmarshal([]byte("a: &x [1, 2.5, true, null, 'q']\nb: *x\nm: {k: 0x1F, <<: {z: 1}}\nt: 2001-01-02\n"), &v))
	out, err := yaml.Marshal(v)
	fmt.Println(string(out), err)

	var c struct {
		Name string
		Srv  map[string]struct {
			Port  int
			Hosts []string
		}
	}
	m, err := toml.Decode("name = \"n\"\n[srv.a]\nport = 80\nhosts = [\"x\", \"y\"]\n[srv.b]\nport = 0x10\nextra = 1.5\n", &c)
	fmt.Println(c, m.Undecoded(), err)
	fmt.Println(toml.NewEncoder(os.Stdout).Encode(c))
	_, err = toml.Decode("a = [1,\n b", &v)
	fmt.Println(err)
}
