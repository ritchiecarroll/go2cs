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
[assembly: GoImplement<node, I>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(V))]
[assembly: GoFieldAccess(typeof(pair))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 154, 9, 0)]
[assembly: GoBoundedGoroutine("main.cs", 267, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 274, 5, 2)]
[assembly: GoBoundedGoroutine("main.cs", 304, 9, 3)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAgSloCAyLi42IKCgtiUgICklICAyoKkkoKisgAXHICApJS4lJSAtoKCpoSCkoKCgpKCgoKCkoKUotKCloKCgoKCgoKUgoKUloKygoKygpaCkoKCkoKCgpKCgoKSgoKCkoKCgoKCgpKCkoKCgpKCgoKCgoKCkpKCkoKYgqKCgqKCgoKCloKCgoKClJaCgoKClqKCgoKWgpKCgoKWgoKmooKSoqSigoKCkpCSkoKCgoKCoqSigoKipKKCkoKi", "240-240:1;242-242:2", "79=main.node.Val;90=main.N.Get;94=main.N.Get;99=main.N.Get;104=main.B.Get;104=main.F.Get;104=main.S.Get;126=main.C.Get;129=main.C.Get;135=main.node.Val;138=main.node.Val;142=main.node.Val;146=main.node.Val;150=main.node.Val;157=main.node.Val;159=main.node.Val;163=main.node.Val;171=main.node.Val;172=main.node.Val;174=main.node.Val;181=main.N.Get;189=main.N.Get;193=main.node.Val;196=main.node.Val;209=main.N.Get", "", "154:29,267:25,274:25,290:27,304:29,310:31,326:21,338:21", "306:50,307:13")]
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
    internal partial struct holder {}
    internal partial struct node {}
    internal partial struct pair {}
    public partial interface I {}
    public partial struct B {}
    public partial struct C {}
    public partial struct F {}
    public partial struct N {}
    public partial struct S {}
    public partial struct V {}
    public partial struct W {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.C)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛC;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛC {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Get(this C c) => main_package.Get⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void report(this C c, channel<bool> gate, channel<nint> ch) => main_package.report⁔(c, gate, ch);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void print(this C c, @string tag) => main_package.print⁔(c, tag);
}
// </MethodForwarders>
