// Package gen is a sibling of forms/plugin, so its import name `plugin` is also a namespace beside it and
// is renamed in C#. A composite literal through that name must still reach the re-exported type.
package gen

import plugin "ForeignAliasSpelling/forms/plugin"

func Generate(names ...string) *plugin.Response {
	r := new(plugin.Response)
	for _, n := range names {
		r.File = append(r.File, &plugin.Response_File{Name: n + ".go", Content: "package " + n})
	}
	last := plugin.Response_File{Name: "last"}
	r.File = append(r.File, &last)
	return r
}
