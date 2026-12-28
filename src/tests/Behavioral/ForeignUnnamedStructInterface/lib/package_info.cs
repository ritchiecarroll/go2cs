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
using static go.ForeignUnnamedStructInterface.lib_package;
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
[assembly: GoDynamicTypeLift("7374727563747b2a466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b2044656570202a7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b2053697a6520696e747d7d", "Doc_List")]
[assembly: GoDynamicTypeLift("7374727563747b426f7820466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e426f783b20462066756e6328297d", "Oneᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b426f7820466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e426f783b205465787420737472696e673b20417272205b325d696e747d", "Casesᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b20466f7572205b5d2a7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b204c65616620696e747d7d", "Doc_One_Two_Three")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b204c65616620696e747d", "Doc_One_Two_Three_Four")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b2053697a6520696e747d", "Doc_List_Deep")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b205468726565205b5d2a7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b20466f7572205b5d2a7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b204c65616620696e747d7d7d", "Doc_One_Two")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b2054776f205b5d2a7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b205468726565205b5d2a7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b20466f7572205b5d2a7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b204c65616620696e747d7d7d7d", "Doc_One")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e436f6d6d6f6e3b205965617220737472696e677d", "Doc_Part")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e4c6162656c3b204e20696e747d", "Δtype")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e4e616d65727d", "Shownᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e56616c75653b205320737472696e677d", "Doc_Val")]
[assembly: GoDynamicTypeLift("7374727563747b496e20466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e426f783b204d206d61705b737472696e675d696e747d", "Held_Part")]
[assembly: GoDynamicTypeLift("7374727563747b496e20466f726569676e556e6e616d6564537472756374496e746572666163652f6c69622e426f787d", "Held_Ptr")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Item, Namer>(Pointer = true)]
[assembly: GoImplement<Item, Namer>]
[assembly: GoImplement<Label, Namer>(Pointer = true)]
[assembly: GoImplement<Shownᴛ1, Namer>(Promoted = true)]
[assembly: GoImplement<Δtype, Namer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Doc))]
[assembly: GoFieldAccess(typeof(Held))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("cases.go", "cases.cs", "AAgMgvT8ABAagoKC")]
[assembly: GoPositionMap("lib.go", "lib.cs", "AAgMgoLYggAwQoKYggABFAAAGoKCgoKCgoKCgoKogoKooAAJDNjW9JqWyKbI")]
// </GoSourcePositionMaps>

namespace go.ForeignUnnamedStructInterface;

using static go.ForeignUnnamedStructInterface.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Namer {}
    public partial struct Box {}
    [GoValueClone("Arr")] public partial struct Casesᴛ1 {}
    public partial struct Common {}
    public partial struct Doc {}
    public partial struct Doc_List {}
    public partial struct Doc_List_Deep {}
    public partial struct Doc_One {}
    public partial struct Doc_One_Two {}
    public partial struct Doc_One_Two_Three {}
    public partial struct Doc_One_Two_Three_Four {}
    public partial struct Doc_Part {}
    public partial struct Doc_Val {}
    public partial struct Held {}
    public partial struct Held_Part {}
    public partial struct Held_Ptr {}
    public partial struct Item {}
    public partial struct Label {}
    public partial struct Oneᴛ1 {}
    public partial struct Shownᴛ1 {}
    public partial struct Value {}
    public partial struct Δtype {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Box)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Common)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCommon;
[GoMethodHost(typeof(lib_package.Item)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛItem;
[GoMethodHost(typeof(lib_package.Label)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛLabel;
[GoMethodHost(typeof(lib_package.Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛValue;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add(this ref Box b, nint n) => lib_package.Add⁔(ref b, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Get(this ref Box b) => lib_package.Get⁔(ref b);
}
partial class libᴛCommon {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Kind(this ref Common c) => lib_package.Kind⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Rename(this ref Common c, @string s) => lib_package.Rename⁔(ref c, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Common c) => lib_package.String⁔(ref c);
}
partial class libᴛItem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Item _) => lib_package.Name⁔(_);
}
partial class libᴛLabel {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Label l) => lib_package.Name⁔(ref l);
}
partial class libᴛValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Num(this Value v) => lib_package.Num⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this Value v) => lib_package.Error⁔(v);
}
// </MethodForwarders>
