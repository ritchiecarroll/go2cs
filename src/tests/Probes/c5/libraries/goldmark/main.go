package main

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

const src = "# Title *em* `code` {#custom .c}\n\nSetext\n===\n\nPara with **bold**, _it_, ~~del~~, <b>raw</b>, [link](http://x.y \"t\"), ![img](a.png), <http://auto.link>, https://www.linkify.com/a_b.\nsoft break  \nhard break\\\nslash &amp; &copy; \"quotes\" -- dash...\n\n> quote\n> - nested\n>   1. deep\n\n- [ ] todo\n- [x] done\n  - child\n\n1. one\n1. two\n\n   para in item\n\n```go {hl=1}\nfunc main() { x < 1 }\n```\n\n    indented code\n\n| a | b | c |\n|:--|--:|:-:|\n| 1 | `x` | **z** |\n| \\| | 2 |\n\n***\n\n<div>\nhtml block\n</div>\n\nFoot[^1] note[^n].\n\n[^1]: First.\n[^n]: Named *note*.\n\nTerm\n: Definition\n\n[ref][R] and [R].\n\n[r]: /url 'ref title'\n\n*a **b* c** _x_y_ `` ` `` \\*esc\\* 日本**語**です\n"

func main() {
	var buf bytes.Buffer
	if err := goldmark.Convert([]byte(src), &buf); err != nil {
		panic(err)
	}
	fmt.Println(buf.String())
	md := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote, extension.DefinitionList, extension.Typographer), goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithAttribute()), goldmark.WithRendererOptions(html.WithHardWraps(), html.WithXHTML(), html.WithUnsafe()))
	buf.Reset()
	fmt.Println(md.Convert([]byte(src), &buf))
	fmt.Println(buf.String())
	doc := md.Parser().Parse(text.NewReader([]byte(src)))
	counts := map[string]int{}
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			counts[n.Kind().String()]++
			if h, ok := n.(*ast.Heading); ok {
				id, _ := h.AttributeString("id")
				fmt.Printf("h%d %s %s\n", h.Level, h.Lines().Value([]byte(src)), id)
			}
			if l, ok := n.(*ast.Link); ok {
				fmt.Printf("link %s %q\n", l.Destination, l.Title)
				return ast.WalkSkipChildren, nil
			}
		}
		return ast.WalkContinue, nil
	})
	fmt.Println(counts)
}
