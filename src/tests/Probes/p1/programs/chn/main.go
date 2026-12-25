package main

import (
	"debug/dwarf"
	"fmt"
	"os"
	"text/template"
	"text/template/parse"
)

func walk(ind string, n parse.Node) {
	fmt.Printf("%s%T type %d pos %d %s\n", ind, n, n.Type(), n.Position(), n)
	switch t := n.(type) {
	case *parse.ListNode:
		for _, x := range t.Nodes {
			walk(ind+" ", x)
		}
	case *parse.ActionNode:
		walk(ind+" ", t.Pipe)
	case *parse.PipeNode:
		for _, c := range t.Cmds {
			walk(ind+" ", c)
		}
	case *parse.CommandNode:
		for _, a := range t.Args {
			walk(ind+" ", a)
		}
	case *parse.ChainNode:
		walk(ind+" ", t.Node)
		c := t.Copy()
		fmt.Printf("%s copy %T type %d pos %d %s\n", ind, c, c.Type(), c.Position(), c)
	}
}

func main() {
	t, err := template.New("t").Parse("ab\n{{(index . 0).Name}} {{ print (.).X.Y (nil) }}")
	fmt.Println(err)
	t, err = template.New("t").Parse("ab\n{{(index . 0).Name}} {{ print (index . 1).X.Y (len .) }}")
	if err != nil {
		fmt.Println(err)
		return
	}
	walk("", t.Root)
	fmt.Println(t.Execute(os.Stdout, []map[string]int{{"Name": 4}, {}}))
	fmt.Println(t.Execute(os.Stdout, []struct{ N int }{{4}, {}}))

	in := &dwarf.IntType{BasicType: dwarf.BasicType{CommonType: dwarf.CommonType{ByteSize: 4, Name: "int"}}}
	for _, d := range []dwarf.Type{
		&dwarf.PtrType{CommonType: dwarf.CommonType{ByteSize: 8, Name: "p"}, Type: in},
		&dwarf.QualType{CommonType: dwarf.CommonType{ByteSize: 5, Name: "q"}, Qual: "const", Type: in},
		&dwarf.TypedefType{CommonType: dwarf.CommonType{ByteSize: 6, Name: "t"}, Type: in},
		&dwarf.ArrayType{CommonType: dwarf.CommonType{ByteSize: 7, Name: "a"}, Type: in, Count: 3},
	} {
		fmt.Printf("%T %s size %d common %+v\n", d, d, d.Size(), *d.Common())
	}
	n := &parse.ChainNode{NodeType: parse.NodeChain, Pos: 9}
	fmt.Println(n.Type(), n.Position(), parse.Node(n).Type(), parse.Node(n).Position())
}
