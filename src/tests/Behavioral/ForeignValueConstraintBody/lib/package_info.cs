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
using static go.ForeignValueConstraintBody.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e673b20636f6d70617261626c657d", "Same_T")]
[assembly: GoInlineConstraintLift("Same", 0, "Same_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Pipe<>), typeof(Stringer))]
[assembly: GoImplement(typeof(Pipe<>), typeof(fmt_package.Stringer))]
[assembly: GoImplement<ID, Equaler<ID>>]
[assembly: GoImplement<ID, Keyed>]
[assembly: GoImplement<ID, Stringer>(Pointer = true)]
[assembly: GoImplement<ID, Stringer>]
[assembly: GoImplement<ID, fmt_package.Stringer>]
[assembly: GoImplement<Marks, Stringer>(Pointer = true)]
[assembly: GoImplement<Marks, Stringer>]
[assembly: GoImplement<Marks, fmt_package.Stringer>]
[assembly: GoImplement<Named, Keyed>]
[assembly: GoImplement<Named, Stringer>]
[assembly: GoImplement<Named, fmt_package.Stringer>(Promoted = true)]
[assembly: GoImplement<Named, fmt_package.Stringer>]
[assembly: GoImplement<Namer, Stringer>]
[assembly: GoImplement<Namer, fmt_package.Stringer>]
[assembly: GoImplement<Point, Keyed>]
[assembly: GoImplement<Point, Stringer>(Pointer = true)]
[assembly: GoImplement<Point, Stringer>]
[assembly: GoImplement<Point, fmt_package.Stringer>]
[assembly: GoImplement<Reading, Keyed>]
[assembly: GoImplement<Reading, Stringer>(Pointer = true)]
[assembly: GoImplement<Reading, Stringer>]
[assembly: GoImplement<Reading, fmt_package.Stringer>]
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
[assembly: GoPositionMap("forms.go", "forms.cs", "AAkYwoKmoLTApMKCpqKCpqKUpKbApMKClMrSgoKU6NiCgqYACArA", "17-17:1;63-67:1", "", "", "", "105:45,106:9")]
[assembly: GoPositionMap("lib.go", "lib.cs", "AA4cgoKClKaCgoKmpsKmoqKClJSCgpSmwoKCooKUlKaigoKigoKmAAcQooKigqaCgpSmwoKigqaoouzCgoKmypS42Li4uIKCgg==", "32-32:1;36-41:1")]
// </GoSourcePositionMaps>

namespace go.ForeignValueConstraintBody;

using static go.ForeignValueConstraintBody.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Equaler<T> {}
    public partial interface Keyed {}
    public partial interface Same_T {}
    public partial interface Stringer {}
    [GoTypeArgs("T")] [GoValueClone("V")] public partial struct Box<T, TΔKeyed> {}
    public partial struct ID {}
    public partial struct K2 {}
    public partial struct Marks {}
    public partial struct Named {}
    public partial struct Point {}
    public partial struct Reading {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface EqualerΔshape<TΔself, T> { static abstract bool Equal(TΔself self, T p0); }
    public interface KeyedΔshape<T> { static abstract @string String(T self); }
    public interface StringerΔshape<T> { static abstract @string String(T self); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct EqualerΔshapeDyn<TΔself, T> : EqualerΔshape<TΔself, T> { static global::System.Func<TΔself, T, bool> ᴛEqual; public static bool Equal(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛEqual, typeof(TΔself), "Equal")(self, p0); }
    public readonly partial struct EqualerΔshapeOf<TΔself, T> : EqualerΔshape<TΔself, T> where TΔself : Equaler<T> { public static bool Equal(TΔself self, T p0) => self.Equal(p0); }
    public readonly partial struct KeyedΔshapeDyn<T> : KeyedΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct KeyedΔshapeOf<T> : KeyedΔshape<T> where T : Keyed { public static @string String(T self) => self.String(); }
    public readonly partial struct StringerΔshapeDyn<T> : StringerΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct StringerΔshapeOf<T> : StringerΔshape<T> where T : Stringer { public static @string String(T self) => self.String(); }
    public readonly partial struct fmtꓸStringerΔshapeDyn<T> : fmtꓸStringerΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Box<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.ID)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛID;
[GoMethodHost(typeof(lib_package.Marks)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMarks;
[GoMethodHost(typeof(lib_package.Namer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNamer;
[GoMethodHost(typeof(lib_package.Pipe<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPipe;
[GoMethodHost(typeof(lib_package.Point)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPoint;
[GoMethodHost(typeof(lib_package.Reading)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛReading;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Is<T, TΔKeyed>(this Box<T, TΔKeyed> b, T v) where TΔKeyed : struct, KeyedΔshape<T> => lib_package.Is⁔<T, TΔKeyed>(b, v);
}
partial class libᴛID {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this ID i, ID o) => lib_package.Equal⁔(i, o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ID i) => lib_package.String⁔(i);
}
partial class libᴛMarks {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Marks m) => lib_package.String⁔(m);
}
partial class libᴛNamer {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string String(this Namer n) => lib_package.String⁔(n);
}
partial class libᴛPipe {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string String<T>(this Pipe<T> p) => lib_package.String⁔<T>(p);
}
partial class libᴛPoint {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Point p) => lib_package.String⁔(p);
}
partial class libᴛReading {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Reading r) => lib_package.String⁔(r);
}
// </MethodForwarders>
