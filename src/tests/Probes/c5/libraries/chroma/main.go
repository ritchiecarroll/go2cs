package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

var sources = map[string]string{
	"go":         "package main\n\n// c\nfunc main() { x := `raw` + \"s\\n\" + 'r'; if x != 0x1F { go f(1.5e3) } }\n",
	"python":     "@dec\nclass A(B):\n    \"\"\"doc\"\"\"\n    def f(self, *a, **k) -> int:\n        return f\"{a!r:>10}\" % 0b11 # c\n",
	"c#":         "using System;\n[Attr] public record R(int X) { string s = $\"a{X:N2}\" + @\"v\"; /* c */ }\n",
	"html":       "<!DOCTYPE html><a href='x' b>t&amp;</a><script>let a = `t${1}`;</script><style>a { color: #fff }</style>",
	"sql":        "SELECT a.*, count(1) FROM t AS a WHERE x = 'y''z' AND n >= 1.5 -- c\nGROUP BY 1;",
	"bash":       "#!/bin/bash\nfor i in $(ls); do echo \"${i%.*}\" 'q' >&2; done # c\ncat <<EOF\nx $y\nEOF\n",
	"json":       `{"a": [1, true, null, "s\u00e9"], "b": {}}`,
	"rust":       "fn main<'a>(x: &'a str) -> Vec<u8> { println!(\"{}\", x); let r = 1..=5u8; }",
	"yaml":       "a: &x\n  - b: 'c' # k\n  - *x\nm: |\n  text\n",
	"markdown":   "# T\n\n*e* **b** `c`\n\n```go\nfunc f() {}\n```\n- [l](u)\n",
	"javascript": "class A { #p = /re+/gi; async *g() { yield* `a${b}`; } }",
}

func main() {
	for _, name := range []string{"go", "python", "c#", "html", "sql", "bash", "json", "rust", "yaml", "markdown", "javascript"} {
		l := lexers.Get(name)
		it, err := chroma.Coalesce(l).Tokenise(nil, sources[name])
		fmt.Println("==", name, l.Config().Name, err)
		for _, t := range it.Tokens() {
			fmt.Printf("%s:%q ", t.Type, t.Value)
		}
		fmt.Println()
	}
	fmt.Println(lexers.Match("x.go").Config().Name, lexers.Match("Dockerfile").Config().Name, lexers.Match("a.nope") == nil, len(lexers.Names(false)), len(styles.Names()))
	it, _ := lexers.Get("go").Tokenise(nil, sources["go"])
	var sb strings.Builder
	f := html.New(html.WithLineNumbers(true), html.WithClasses(true), html.HighlightLines([][2]int{{3, 4}}), html.LineNumbersInTable(true))
	fmt.Println(f.Format(&sb, styles.Get("monokai"), it), sb.String())
	sb.Reset()
	f.WriteCSS(&sb, styles.Get("github"))
	fmt.Println(sb.Len(), strings.Count(sb.String(), "\n"))
	for _, n := range []string{"terminal256", "terminal16m", "svg", "noop"} {
		it, _ := lexers.Get("go").Tokenise(nil, sources["go"])
		sb.Reset()
		err := formatters.Get(n).Format(&sb, styles.Get("dracula"), it)
		fmt.Printf("%s %v %q\n", n, err, sb.String())
	}
	r := lipgloss.NewRenderer(io.Discard, termenv.WithProfile(termenv.TrueColor))
	st := r.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("63")).PaddingTop(1).PaddingLeft(4).Width(22).Align(lipgloss.Center).Border(lipgloss.RoundedBorder(), true, false).Margin(1)
	fmt.Printf("%q\n", st.Render("Hello, kitty. 日本 with wrapping text"))
	a, b := r.NewStyle().Border(lipgloss.NormalBorder()).Render("a\nbb"), r.NewStyle().Italic(true).Underline(true).Render("x")
	fmt.Println(lipgloss.JoinHorizontal(lipgloss.Bottom, a, b, a))
	fmt.Println(lipgloss.JoinVertical(lipgloss.Right, a, "longer line"), lipgloss.Width("日本é"), lipgloss.Height("a\nb"))
	fmt.Println(lipgloss.Place(20, 3, lipgloss.Center, lipgloss.Center, "mid", lipgloss.WithWhitespaceChars("猫咪")))
}
