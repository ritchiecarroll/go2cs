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
[assembly: GoImplement<C, G>(Pointer = true)]
[assembly: GoImplement<C, G>]
[assembly: GoImplement<SI, G>(Promoted = true)]
[assembly: GoImplement<SI, G>]
[assembly: GoImplement<V, G>]
[assembly: GoImplement<W, G>]
[assembly: GoImplement<WP, G>(Promoted = true)]
[assembly: GoImplement<node, I>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(SI))]
[assembly: GoFieldAccess(typeof(V))]
[assembly: GoFieldAccess(typeof(pair))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 181, 9, 0)]
[assembly: GoBoundedGoroutine("main.cs", 307, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 314, 5, 2)]
[assembly: GoBoundedGoroutine("main.cs", 346, 9, 3)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAgSloCAyLi42IKCgoLYlICApJSAgMqCpJKCorIAIyiAgKSAgKSUlLiUuICApIC2goKmhIKSgoKCkoKCgoKSgpSi0oKWgoKCgoKCgpSCgpSWgpKCgpKCloKCgoKCgoKWgpKCgpKCgoKSgoKCkoKCgpKCgoKCgoKSgpKCgoKSgoKCgoKCgpKSgpKCmIKigoKigoKCgpiSkpKWgoKCgoKUloKCgoKWooKCgpaCkoKCgoKCloKCpqKCkqKkooKCgpKQkpKCgoKCgqKkooKCoqSigpKCoqaCgqKygoKigoKioqaAgMaCgqKCooKmgMSUoqKi", "274-274:1;276-276:2;312-312:1", "94=main.node.Val;105=main.N.Get;109=main.N.Get;114=main.N.Get;119=main.B.Get;119=main.F.Get;119=main.S.Get;141=main.C.Get;144=main.C.Get;160=main.node.Val;163=main.node.Val;167=main.node.Val;171=main.node.Val;175=main.node.Val;182=main.node.Val;184=main.node.Val;188=main.node.Val;196=main.node.Val;197=main.node.Val;199=main.node.Val;206=main.N.Get;214=main.N.Get;218=main.buf.bump;218=main.node.Val;219=main.N.Get;220=main.node.Val;225=main.node.Val;228=main.node.Val;241=main.N.Get;300=main.node.Val;301=main.node.Val;304=main.node.Val;307=main.node.Val;308=main.node.Val;317=main.node.Val;319=main.node.Plus;324=main.node.Val;329=main.node.Val", "", "181:29,307:25,314:25,332:27,346:29,352:31,368:21,380:21", "348:50,349:13")]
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
    internal partial struct buf {}
    internal partial struct holder {}
    internal partial struct node {}
    internal partial struct pair {}
    public partial interface G {}
    public partial interface I {}
    public partial struct B {}
    public partial struct C {}
    public partial struct F {}
    public partial struct N {}
    public partial struct S {}
    public partial struct SI {}
    public partial struct V {}
    public partial struct W {}
    public partial struct WP {}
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
