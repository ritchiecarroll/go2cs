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
[assembly: GoDynamicTypeLift("696e746572666163657b546167282920737472696e673b207e5b345d627974657d", "withMethod_T")]
[assembly: GoDynamicTypeLift("7374727563747b5620417d", "inStruct_R0")]
[assembly: GoDynamicTypeLift("7374727563747b76205b325d676f3263732f54797065506172616d41727261794c69742e636f6e76486f6c6465727d", "field_R0")]
[assembly: GoInlineConstraintLift("withMethod", 0, "withMethod_T")]
[assembly: GoTypeAlias("Same", "go.array<nint>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(tagged), typeof(withMethod_T<tagged>))]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(holder<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("conversions.go", "conversions.cs", "AAwYwKTApMKCgqbApMCkwoKCgqbQpMCkkJTCgoLuoMjCgoKCggAIBsiCgqbApJCUoJSQlMKCgpSCgoKClAAKDsCikJSigJIACxjApMCkwKTCgqbSgoKCgoKCxsCkoIDkwoKCpsKCgoKmwoKCgoKmwoKCgIC2wKTSopTqgoKCpoKUsoLGsoKmoJSQlLKCxqKCpoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCkoKCgoKCgoKCgoKCxoKCgoKCgoKCgoKCgoKCgoKmgoKCgoCAkoCAkoCAkoCAkoCAkoCAkpCAkpCAkoCAkoCAkoCAtoKCgg==", "100-100:1;162-162:1;177-181:1;273-273:1;274-274:2;275-275:3;276-276:4;277-277:5;278-278:6;279-279:7;280-280:8;281-281:9;282-282:10;283-283:11", "", "", "", "199:46,200:9,356:39,357:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABEcoKSQgpCCkIKQgpCCkIKQgpCCkIKQgpCCkIKQgqKCgpSUqJSigoKClKKCgpSQgpDCkPiQgpCUkIKQlqCyoIKggqCS0ICyoIKQgqCCsIKggpCCkJLAgID4kJaQktDAgKKigpTGgoSCgoLCgoKCgoKCgoKigoKCkoKCpoKCgoKCgoKCsoKSkoKSkqKCgoKSgoKSgoKCgg==", "70-70:1")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface withMethod_T<ΔT> {}
    internal partial struct addr {}
    internal partial struct again {}
    [GoValueClone("v")] internal partial struct box<T> {}
    internal partial struct buf {}
    internal partial struct convEmpty {}
    internal partial struct convGrid {}
    [GoValueClone("bits")] internal partial struct convHolder {}
    internal partial struct convPair {}
    [GoValueClone("v")] internal partial struct field_R0 {}
    [GoValueClone("v")] internal partial struct holder<A, T> {}
    [GoValueClone("V")] internal partial struct inStruct_R0<A> {}
    internal partial struct nest<A, T> {}
    [GoLocalName("cells", Number = 1)] internal partial struct omitted_cells {}
    internal partial struct tagged {}
    internal partial struct vec<E> {}
    public partial struct Grid {}
    public partial struct Hash {}
    public partial struct Names {}
    public partial struct P {}
    public partial struct Pair {}
    public partial struct Points {}
    [GoValueClone("a")] public partial struct cell {}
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
[GoMethodHost(typeof(main_package.holder<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛholder;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛholder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void set<A, T>(this ref holder<A, T> h, T x, T y) where A : /* ~[2]T */ IArray<T>, new() => main_package.set⁔<A, T>(ref h, x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static A make<A, T>(this holder<A, T> h, T x) where A : /* ~[2]T */ IArray<T>, new() => main_package.make⁔<A, T>(h, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static A first<A, T>(this holder<A, T> h, T x) where A : /* ~[2]T */ IArray<T>, new() => main_package.first⁔<A, T>(h, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static A second<A, T>(this holder<A, T> h, T x) where A : /* ~[2]T */ IArray<T>, new() => main_package.second⁔<A, T>(h, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clear<A, T>(this ref holder<A, T> h) where A : /* ~[2]T */ IArray<T>, new() => main_package.clear⁔<A, T>(ref h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static A reset<A, T>(this ref holder<A, T> h, ж<A> Ꮡp, slice<A> s, A a) where A : /* ~[2]T */ IArray<T>, new() => main_package.reset⁔<A, T>(ref h, Ꮡp, s, a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (A, bool) orErr<A, T>(this ref holder<A, T> h, T x, bool fail) where A : /* ~[2]T */ IArray<T>, new() => main_package.orErr⁔<A, T>(ref h, x, fail);
}
// </MethodForwarders>
