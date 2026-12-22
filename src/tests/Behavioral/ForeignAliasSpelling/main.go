// ForeignAliasSpelling guards four names of other packages' types that C# cannot resolve as Go spells them.
//
//   - An UNEXPORTED alias, read as a result type: golang/protobuf's ptypes declares `name := proto.MessageName(m)`
//     over `type messageName = string`, and emitted `proto.messageName name` (CS0426).
//   - An alias in a composite literal through an import qualifier that is renamed in C#: golang/protobuf's
//     generator writes `&plugin.CodeGeneratorResponse_File{…}` over `package plugin_go`, and emitted
//     `new Δplugin.CodeGeneratorResponse_File(…)` (CS0426).
//   - An alias whose target's package has the name of the alias's own: gin's Engine has methods over
//     `*template.Template` and `template.FuncMap` of html/template, whose FuncMap is text/template's. The walk to the
//     target bound `template` to text/template for every method forwarder (CS1503).
//   - A type of a package a C# keyword names, which is a namespace too: apimachinery's managedfieldstest reaches
//     managedfields/internal through managedfields' aliases, spelled `Δinternal.TypeConverter`, and the using supplied
//     for it read `using @internal = …;` (CS0246).
package main

import (
	"fmt"

	"ForeignAliasSpelling/engine"
	"ForeignAliasSpelling/forms/gen"
	"ForeignAliasSpelling/html/template"
	"ForeignAliasSpelling/managed"
	"ForeignAliasSpelling/managed/managedtest"
	"ForeignAliasSpelling/words"
)

func main() {
	name := words.Name(0)
	var other = words.Name(1)
	name += "-" + other
	list := words.Names()
	list = append(list, name)
	at := words.At(3, 4)
	at.X++
	origin := words.Origin()
	origin.Y = at.X
	fmt.Println(name, list, len(list), *at, origin)

	for _, f := range gen.Generate("one", "two").File {
		fmt.Printf("%s %q\n", f.Name, f.Content)
	}

	e := &engine.Engine{}
	e.SetTemplate(&template.Template{HTML: "p"})
	fmt.Println(e.Render("twice", "x"))
	e.SetFuncMap(template.FuncMap{"twice": func(s string) string { return s + s }})
	fmt.Println(e.Render("twice", "x"), e.Len())

	fmt.Println(managedtest.Run(managed.Default(), "a", "b"))
}
