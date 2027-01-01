// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.main_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("loops.go", "loops.cs", "AAgWgoKmgoKCyoKigpSUgoaigoaUhqKCgqKClJSUhqKSlJSCgoI=", "47-52:1;60-60:1", "", "45=Invoke/1/1/5", "26:21,36:21,44:21,49:29", "60:54", "1=0:1,35=1:7,40=2:2000,45=1:3,59=3:900\ngrammar.y\nother.y\nmain.go", "26-27:plainLoop-range1;36-40:namedLoops-range1;46-52:namedLoops-range2;49-50:namedLoops.func1-range1:namedLoops.func1;60-61:loopInThisFile-range1")]
[assembly: GoPositionMap("main.go", "main.cs", "AA0cgoKUgoKCqIKUgqamlIKCiIiIiIiMhLyCgoaGhoSugoKYgoaYgJKCgsqYgoaQkoKYgqqCgoKClIKkgqaCzoKYgoKCgriCgoaSgpSmgoKmgoKCgoKCgoQ=", "94-96:1;99-104:2;107-107:3;123-123:1;136-152:1;174-177:1", "120=main.tag.show", "38=at/1/1/1;39=at/1/1/1;40=at/1/1/1;41=at/1/1/1;42=by/1/1/1;43=at/1/1/1,by/1/1/2,on/1/1/3;44=by/1/1/1", "84:17", "81:42,82:9,92:84,93:9", "1=0:1,40=0:99,43=1:50,44=1:9,47=1:60,48=2:99,51=1:70,52=2:9,55=1:80,56=1:200,59=1:90,60=3:7,61=4:5,62=1:91,65=1:120,66=5:4,73=6:10,78=7:300,81=8:7,84=9:8,93=10:10,99=11:10,103=11:3,107=10:11,119=12:5,123=13:5,129=14:40,135=1:200,156=15:77,161=16:12,174=17:1,195=18:1\nmain.go\nother.go\na.go\nb.go\nc.go\nsub/gram.y\n/usr/share/gram.y\n\n../up/gram.y\none.y\ntwo.y\nvalues.y\nvalues.go\nfail.y\ncall.y\nstack.y\nspawn.y\nlast.go")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct tag {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.tag)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛtag;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛtag {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void show(this tag t) => main_package.show⁔(t);
}
// </MethodForwarders>
