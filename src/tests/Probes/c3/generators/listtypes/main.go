// listtypes writes one line for each exported type of Go's library that has methods, `path package Name methods`: with
// -interfaces the interfaces, else every other type. embi.py and embs.py read it as $LIST.
package main

import (
	"flag"
	"fmt"
	"go/types"
	"log"
	"strings"

	"golang.org/x/tools/go/packages"
)

func main() {
	interfaces := flag.Bool("interfaces", false, "list the interfaces")
	flag.Parse()

	mode := packages.NeedName | packages.NeedTypes | packages.NeedImports | packages.NeedDeps
	std, err := packages.Load(&packages.Config{Mode: mode}, "std")

	if err != nil {
		log.Fatal(err)
	}

	for _, pkg := range std {
		if strings.Contains(pkg.PkgPath, "internal") || strings.HasPrefix(pkg.PkgPath, "vendor") || pkg.PkgPath == "unsafe" {
			continue
		}

		for _, name := range pkg.Types.Scope().Names() {
			typeName, ok := pkg.Types.Scope().Lookup(name).(*types.TypeName)

			if !ok || !typeName.Exported() || typeName.IsAlias() {
				continue
			}

			named, ok := typeName.Type().(*types.Named)

			if !ok || named.TypeParams().Len() > 0 {
				continue
			}

			count := 0

			switch underlying := named.Underlying().(type) {
			case *types.Interface:
				if *interfaces && underlying.IsMethodSet() {
					count = underlying.NumMethods()
				}
			case *types.Pointer:
			default:
				methods := types.NewMethodSet(types.NewPointer(named))

				// An embedded field with the name of one of its methods hides the method.
				if !*interfaces && !strings.HasPrefix(pkg.PkgPath, "syscall") && methods.Lookup(pkg.Types, name) == nil {
					count = methods.Len()
				}
			}

			if count > 0 {
				fmt.Println(pkg.PkgPath, pkg.Types.Name(), name, count)
			}
		}
	}
}
