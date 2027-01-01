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
using static go.ConstraintStructEmbeddedInterface.lib_package;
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
[assembly: GoImplement(typeof(Box<>), typeof(Setter))]
[assembly: GoImplement(typeof(Box<>), typeof(Setter), Promoted = true)]
[assembly: GoImplement<Deep, Namer>(Promoted = true)]
[assembly: GoImplement<Deep, Namer>]
[assembly: GoImplement<Hid, Namer>]
[assembly: GoImplement<Hid, hidden>(Promoted = true)]
[assembly: GoImplement<Item, Namer>(Pointer = true)]
[assembly: GoImplement<Item, Setter>(Pointer = true)]
[assembly: GoImplement<Log, Logger>(Pointer = true)]
[assembly: GoImplement<Log, Namer>(Pointer = true)]
[assembly: GoImplement<Logged, Logger>(Promoted = true)]
[assembly: GoImplement<Logged, Logger>]
[assembly: GoImplement<Low, Namer>(Pointer = true)]
[assembly: GoImplement<Low, Namer>]
[assembly: GoImplement<Named, Namer>(Promoted = true)]
[assembly: GoImplement<Named, Namer>]
[assembly: GoImplement<Ptr, Namer>(Promoted = true)]
[assembly: GoImplement<Ptr, Namer>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABQelICAABQklJCUwIAACAjAgKTCgpQ=")]
[assembly: GoPositionMap("witness.go", "witness.cs", "ABMckqCygqKCABAg2A==")]
// </GoSourcePositionMaps>

namespace go.ConstraintStructEmbeddedInterface;

using static go.ConstraintStructEmbeddedInterface.lib_package;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("lib", ImportPath = "go2cs/ConstraintStructEmbeddedInterface/lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Logger {}
    public partial interface Namer {}
    public partial interface Pair<A> {}
    public partial interface Setter {}
    public partial interface hidden {}
    [GoValueClone("V")] public partial struct Box<T> {}
    public partial struct Deep {}
    public partial struct Hid {}
    public partial struct Item {}
    public partial struct Log {}
    public partial struct Logged {}
    public partial struct Low {}
    public partial struct Named {}
    public partial struct Ptr {}
    [GoTypeArgs("T")] public partial struct Shelf<T, TΔNamer> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface NamerΔshape<T> { static abstract @string Name(T self); }
    public readonly partial struct NamerΔshapeDyn<T> : NamerΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct NamerΔshapeOf<T> : NamerΔshape<T> where T : Namer { public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Item)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛItem;
[GoMethodHost(typeof(lib_package.Log)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛLog;
[GoMethodHost(typeof(lib_package.Low)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛLow;
[GoMethodHost(typeof(lib_package.Shelf<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛShelf;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Own<T>(this ref Box<T> b) => lib_package.Own⁔<T>(ref b);
}
partial class libᴛItem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Item i) => lib_package.Name⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Set(this ref Item i, @string s) => lib_package.Set⁔(ref i, s);
}
partial class libᴛLog {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Log i) => lib_package.Name⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Logf(this ref Log i, @string f, params ꓸꓸꓸany aʗp) => lib_package.Logf⁔(ref i, f, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Reset(this ref Log i) => lib_package.Reset⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) Move(this ref Log i, nint dx, nint dy, ж<slice<nint>> Ꮡinto) => lib_package.Move⁔(ref i, dx, dy, Ꮡinto);
}
partial class libᴛLow {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Low l) => lib_package.Name⁔(l);
}
partial class libᴛShelf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Shelf<T, TΔNamer>> Add<T, TΔNamer>(this ж<Shelf<T, TΔNamer>> Ꮡs, T x) where TΔNamer : struct, NamerΔshape<T> => lib_package.Add⁔<T, TΔNamer>(Ꮡs, x);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string /*r*/ Names<T, TΔNamer>(this ref Shelf<T, TΔNamer> s) where TΔNamer : struct, NamerΔshape<T> => lib_package.Names⁔<T, TΔNamer>(ref s);
}
// </MethodForwarders>
