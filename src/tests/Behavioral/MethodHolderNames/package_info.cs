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
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e743b20537472696e67282920737472696e673b205772697465537472696e6728737472696e67292028696e742c206572726f72297d", "lengths_s")]
[assembly: GoTypeAlias("Crate", "go.main_package.Box")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<container, lengths_s>(Pointer = true)]
[assembly: GoImplement<encoding, store>]
[assembly: GoImplement<memory, store>]
[assembly: GoImplement<step, chain>]
[assembly: GoImplement<sync, store>]
[assembly: GoImplement<text, chain>(Promoted = true)]
[assembly: GoImplement<text, chain>]
[assembly: GoImplement<unicode, store>(Pointer = true)]
[assembly: GoImplement<words, sort_package.Interface>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Chest))]
[assembly: GoFieldAccess(typeof(Seal))]
[assembly: GoFieldAccess(typeof(Tag))]
[assembly: GoFieldAccess(typeof(container))]
[assembly: GoFieldAccess(typeof(unicode))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("embeds.go", "embeds.cs", "ABMskoCAogAKEICAogAGEIKSoIDqggAJFKCAooCA/gAMCPSKgqaCgoKCgpSCxIKUgoLUgoLC")]
[assembly: GoPositionMap("forms.go", "forms.cs", "ABUolpaigpSUgoKUgpSClIKUgpSUlMS2lLbcgoKC7oKCgqaCgpSCgpSCgg==")]
[assembly: GoPositionMap("main.go", "main.cs", "AA4clNiUgoKmlIKCpoKUpKaCpqiClLSm7JSaAAYQxIKCgoKCgoKCgpSClJSCloKCopSCgoI=", "", "103=main.Box.Scale")]
[assembly: GoPositionMap("others.go", "others.cs", "AAscgoKUgpaU2pSUmIKCpoKClIKClII=")]
[assembly: GoPositionMap("shadow.go", "shadow.cs", "AAoSgoKolpaUgoKC")]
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
    internal partial interface chain {}
    internal partial interface lengths_s {}
    internal partial interface store {}
    [GoBoxViews] internal partial struct container {}
    internal partial struct encoding {}
    internal partial struct gauge {}
    internal partial struct math {}
    internal partial struct memory {}
    internal partial struct meter {}
    internal partial struct step {}
    internal partial struct sync {}
    internal partial struct text {}
    internal partial struct unicode {}
    internal partial struct words {}
    public partial struct Box {}
    [GoBoxViews] public partial struct Chest {}
    public partial struct Kind {}
    [GoValueClone("a", "b")] public partial struct Pair<T> {}
    [GoBoxViews] public partial struct Seal {}
    public partial struct Shelf {}
    public partial struct SliceBuilder {}
    [GoBoxViews] public partial struct Tag {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(global::go.math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(global::go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(global::go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.Box)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛBox;
[GoMethodHost(typeof(main_package.Chest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛChest;
[GoMethodHost(typeof(main_package.Pair<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛPair;
[GoMethodHost(typeof(main_package.Shelf)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛShelf;
[GoMethodHost(typeof(main_package.SliceBuilder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛSliceBuilder;
[GoMethodHost(typeof(main_package.container)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛcontainer;
[GoMethodHost(typeof(main_package.encoding)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛencoding;
[GoMethodHost(typeof(main_package.math)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛmath;
[GoMethodHost(typeof(main_package.memory)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛmemory;
[GoMethodHost(typeof(main_package.meter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛmeter;
[GoMethodHost(typeof(main_package.sync)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛsync;
[GoMethodHost(typeof(main_package.text)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛtext;
[GoMethodHost(typeof(main_package.unicode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛunicode;
[GoMethodHost(typeof(main_package.words)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛwords;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Limit(this Box b) => main_package.Limit⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count(this ref Box b) => main_package.Count⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Kind Kind(this Box b) => main_package.Kind⁔(b);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Scale(this Box b) => main_package.Scale⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Describe(this Box b, any v) => main_package.Describe⁔(b, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Class(this Box b, any v) => main_package.Class⁔(b, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Total(this Crate c) => main_package.Total⁔(c);
}
partial class mainᴛChest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Tag Tag(this ref Chest c) => main_package.Tag⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<nint> Seal(this ж<Chest> Ꮡc) => main_package.Seal⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Forms(this ж<Chest> Ꮡc, any v) => main_package.Forms⁔(Ꮡc, v);
}
partial class mainᴛPair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Scale<T>(this Pair<T> p) => main_package.Scale⁔<T>(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Limit<T>(this ref Pair<T> p) => main_package.Limit⁔<T>(ref p);
}
partial class mainᴛShelf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Limit(this Shelf s) => main_package.Limit⁔(s);
}
partial class mainᴛSliceBuilder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Limit(this ref main_package.SliceBuilder s) => main_package.Limit⁔(ref s);
}
partial class mainᴛcontainer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Limit(this ref container c) => main_package.Limit⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this ref container c) => main_package.Len⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) WriteString(this ж<container> Ꮡc, @string s) => main_package.WriteString⁔(Ꮡc, s);
}
partial class mainᴛencoding {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Get(this encoding e, @string k) => main_package.Get⁔(e, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Scale(this encoding e) => main_package.Scale⁔(e);
}
partial class mainᴛmath {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Limit(this ref main_package.math m) => main_package.Limit⁔(ref m);
}
partial class mainᴛmemory {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Get(this memory m, @string k) => main_package.Get⁔(m, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Put(this memory m, @string k, @string v) => main_package.Put⁔(m, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Limit(this memory m) => main_package.Limit⁔(m);
}
partial class mainᴛmeter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Limit(this meter m) => main_package.Limit⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Scale(this meter m, nint main) => main_package.Scale⁔(m, main);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Count(this meter m) => main_package.Count⁔(m);
}
partial class mainᴛsync {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Get(this main_package.sync recvᴛ, @string k) => main_package.Get⁔(recvᴛ, k);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Limit(this main_package.sync recvᴛ) => main_package.Limit⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint Put(this main_package.sync recvᴛ, @string k, @string v) => main_package.Put⁔(recvᴛ, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Scale(this main_package.sync s) => main_package.Scale⁔(s);
}
partial class mainᴛtext {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Limit(this text t) => main_package.Limit⁔(t);
}
partial class mainᴛunicode {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Get(this main_package.unicode recvᴛ, @string k) => main_package.Get⁔(recvᴛ, k);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint Put(this ref main_package.unicode u, @string k, @string v) => main_package.Put⁔(ref u, k, v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Limit(this main_package.unicode u) => main_package.Limit⁔(u);
}
partial class mainᴛwords {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this words w) => main_package.Len⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this words w, nint i, nint j) => main_package.Less⁔(w, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this words w, nint i, nint j) => main_package.Swap⁔(w, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint cap(this words w) => main_package.cap⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint bits(this words w) => main_package.bits⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Sort(this words w) => main_package.Sort⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Run(this words w) => main_package.Run⁔(w);
}
// </MethodForwarders>
