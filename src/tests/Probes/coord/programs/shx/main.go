// shx: mvdan.cc/sh, the parser, the printer and the interpreter of shell scripts, beside Go.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/interp"
	"mvdan.cc/sh/v3/syntax"
)

var scripts = []string{
	`echo hello   world; for i in 1 2 3; do echo "n $i"; done`,
	"x=5\nwhile [ $x -gt 0 ]; do echo $x; x=$((x-1)); done",
	`f() { local a=$1; echo "f:$a"; return 3; }; f one || echo "rc $?"`,
	`case "abc" in a*) echo starts;; *) echo no;; esac`,
	`arr=(a b c); echo ${arr[1]} ${#arr[@]}; arr+=(d); for v in "${arr[@]}"; do printf '%s,' "$v"; done; echo`,
	`s=hello; echo ${s^^} ${s:1:3} ${s/l/L} ${s//l/L} ${#s} ${s%lo} ${s#he}`,
	`echo $((1 + 2 * 3 ** 2)) $(( (7 / 2) % 2 )) $((5 > 3 ? 10 : 20)) $((0x1f)) $((x = 4, x << 2))`,
	`echo {a,b}{1..3} {01..03}; echo "a b" 'c d' $'e\tf'`,
	"cat <<EOT\nheredoc $((40+2))\nEOT\n",
	`(exit 7); echo $?; true && echo yes; false || echo no; ! true; echo $?`,
	`declare -A m; m[k]=v; m[z]=w; echo ${m[k]} ${#m[@]}; unset m[k]; echo ${#m[@]}`,
	`if [[ foobar == foo* && 3 -lt 10 ]]; then echo glob; fi; [[ abc =~ ^a(.)c$ ]] && echo ${BASH_REMATCH[1]}`,
	`echo one two three | { read a b; echo "$b/$a"; }`,
	`set -- p q r; echo $# $2 $@; shift; echo $1; echo ${undefined:-default} ${1:+set}`,
	`trap 'echo bye' EXIT; echo work`,
	`foo=1 && { foo=2; }; echo $foo; (foo=3); echo $foo; echo $(echo sub $(echo nested))`,
	`until false; do echo once; break; done; for ((i=0;i<3;i++)); do [ $i = 1 ] && continue; echo c$i; done`,
	`echo "unterminated`,
	`if true; then echo x`,
	`for x in; do :; done; echo ${`,
}

func main() {
	printers := []*syntax.Printer{syntax.NewPrinter(), syntax.NewPrinter(syntax.Indent(2), syntax.BinaryNextLine(true)), syntax.NewPrinter(syntax.Minify(true))}
	for i, src := range scripts {
		file, err := syntax.NewParser(syntax.KeepComments(true)).Parse(strings.NewReader(src), fmt.Sprintf("s%d.sh", i))
		if err != nil {
			fmt.Printf("== %d parse: %v (%T)\n", i, err, err)
			continue
		}
		for p, printer := range printers {
			var sb strings.Builder
			if err := printer.Print(&sb, file); err != nil {
				fmt.Println(i, p, err)
			}
			fmt.Printf("== %d.%d\n%s", i, p, sb.String())
		}
		nodes := map[string]int{}
		syntax.Walk(file, func(n syntax.Node) bool {
			if n != nil {
				nodes[fmt.Sprintf("%T", n)]++
			}
			return true
		})
		fmt.Println(nodes)
		var out strings.Builder
		r, err := interp.New(interp.StdIO(strings.NewReader(""), &out, &out), interp.Env(expand.ListEnviron("HOME=/h", "PATH=/bin")))
		if err != nil {
			fmt.Println("new", err)
			continue
		}
		err = r.Run(context.Background(), file)
		fmt.Printf("-- out\n%s-- %v\n", out.String(), err)
	}
	doc, err := syntax.NewParser().Document(strings.NewReader("a $b ${c:-d}"))
	fmt.Println(doc != nil, err)
	fields, err := expand.Fields(&expand.Config{Env: expand.ListEnviron("b=1 2")}, doc)
	fmt.Println(fields, err)
	fmt.Fprintln(os.Stdout, "done")
}
