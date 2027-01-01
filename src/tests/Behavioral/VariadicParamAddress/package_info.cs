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
[assembly: GoInlineConstraintLift("g10", 1, "g10_P")]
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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(packInner))]
[assembly: GoFieldAccess(typeof(packItem))]
[assembly: GoFieldAccess(typeof(packText))]
[assembly: GoFieldAccess(typeof(server))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("fields.cs", 106, 5, 0)]
[assembly: GoBoundedGoroutine("main.cs", 101, 5, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("fields.go", "fields.cs", "ABMcoICiAA0YoICikqCApKCQoqCAgICiooKSlKKCgoKkoJCAoqKCoICSpKCAgICiooKClKKCgpSCgpT02IKkoICioKKgpKCAgKKggICioICAoqCAgKKggICAoqCAgKKigoKCkoKUooKCgoKkoKKikICAkqiCgoKCAAoCgoKSgoI=", "47-47:1;101-101:1")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwWooKCAAcQgoKUpqKCppSg6JSigoKCpqKmooCAkoKCgoKmooCAkoKCgqaigoKCgoKCgoKmooCSgoKClNiygoKmooKClKaigoLqooKCpoKCgpSmkoKCpqKSgoKUgoKSgICSgoKUkICAkqiigoKCgoKCgqaigoKmooKCgpSmooKCgsqUooKCpoKCgoKCgoKCgoKCgoKCgpKCgoKCgoKCgoKCgoKCgoKCgoKC", "50-50:1;54-54:1;63-63:1;73-77:1;83-83:1;136-140:1;143-148:2;144-144:2.1;149-149:3", "", "192=Invoke/1/1/5", "116:17", "113:43,114:9")]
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
    internal partial interface g10_P<T> {}
    internal partial struct holder {}
    internal partial struct list {}
    internal partial struct option {}
    [GoBoxViews] internal partial struct packInner {}
    [GoBoxViews] [GoValueClone("@in")] internal partial struct packItem {}
    internal partial struct packText {}
    internal partial struct server {}
    internal partial struct stack<T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface g10_PΔshape<TΔself, T> { static abstract void inc(TΔself self); }
    internal readonly partial struct g10_PΔshapeOf<TΔself, T> : g10_PΔshape<TΔself, T> where TΔself : g10_P<T> { public static void inc(TΔself self) => self.inc(); }
    internal readonly partial struct packItemжg10_PΔshape : g10_PΔshape<ж<packItem>, packItem> { public static void inc(ж<packItem> self) => self.inc(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.stack<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛstack;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛstack {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint push<T>(this ref stack<T> s, params variadic<T> valsʗp) => main_package.push⁔<T>(ref s, valsʗp);
}
// </MethodForwarders>
