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
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "inline_T")]
[assembly: GoInlineConstraintLift("eqInline", 0, "eqInline_T")]
[assembly: GoInlineConstraintLift("inline", 0, "inline_T")]
[assembly: GoInlineConstraintLift("less", 0, "less_T")]
[assembly: GoInlineConstraintLift("sorted", 1, "sorted_E")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<p, equalLesser<p>>(ConstraintProxy = true)]
[assembly: GoImplement<v, equalLesser<v>>]
[assembly: GoImplement<v, go.PointerArgumentContainers.lib_package.Named>]
[assembly: GoImplement<v, inline_T>]
[assembly: GoImplement<v, namer>]
[assembly: GoImplement<v, sorted_E<v>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(p))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABMkgpKgoqAACw7CgqbAgKLAgOLAgOLSgpTkwICiwICisICiwICiwKKggKKggKLAgKLAgKLAgICAgKLCgoKCpMCAgICiwICAgICiwoCSgoKkwICAopKgosCAosCAopCSoICiwICiopSkpKSkwICAosCAoqKCgpSU0oKCgpQACxKClMKCgpTalKCAxIKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKSgoKSkoKCgoKU", "61-61:1;66-66:1;154-154:1", "", "", "", "230:49,231:9")]
[assembly: GoPositionMap("siblings.go", "siblings.cs", "AAwcgriwgKKwgKLQgKKwgKLSopSUkIKQgqCCoNSygoKmlLKCooKmlKCC0oKU6oKCgoKCgoKCgoKCgvKCgsKCgoKCloKCgoKCgg==", "72-72:1")]
// </GoSourcePositionMaps>

namespace go;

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
    internal partial interface eqInline_T<T> {}
    internal partial interface equalLesser<T> {}
    internal partial interface equaler<T> {}
    internal partial interface failure {}
    internal partial interface inline_T {}
    internal partial interface less_T<T> {}
    internal partial interface namer {}
    internal partial interface sorted_E<E> {}
    internal partial struct anyBox {}
    internal partial struct apiError {}
    internal partial struct holds {}
    internal partial struct lister<T> {}
    internal partial struct p {}
    internal partial struct pairs<K, T> {}
    internal partial struct ps {}
    internal partial struct v {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸPointerArgumentContainersꓸlib() => builtin.initPackage(typeof(PointerArgumentContainers.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface eqInline_TΔshape<TΔself, T> { static abstract bool Equal(TΔself self, T p0); }
    internal interface equalLesserΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    internal interface equalerΔshape<TΔself, T> { static abstract bool Equal(TΔself self, T p0); }
    internal interface failureΔshape<T> { static abstract nint Code(T self); static abstract @string Error(T self); }
    internal interface inline_TΔshape<T> { static abstract @string Name(T self); }
    internal interface less_TΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    internal interface namerΔshape<T> { static abstract @string Name(T self); }
    internal interface sorted_EΔshape<T, E> { static abstract bool Less(T self, E p0); }
    internal readonly partial struct apiErrorжfailureΔshape : failureΔshape<ж<apiError>> { public static nint Code(ж<apiError> self) => self.Code(); public static @string Error(ж<apiError> self) => self.Error(); }
    internal readonly partial struct eqInline_TΔshapeOf<TΔself, T> : eqInline_TΔshape<TΔself, T> where TΔself : eqInline_T<T> { public static bool Equal(TΔself self, T p0) => self.Equal(p0); }
    internal readonly partial struct equalLesserΔshapeOf<TΔself, T> : equalLesserΔshape<TΔself, T> where TΔself : equalLesser<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    internal readonly partial struct equalerΔshapeOf<TΔself, T> : equalerΔshape<TΔself, T> where TΔself : equaler<T> { public static bool Equal(TΔself self, T p0) => self.Equal(p0); }
    internal readonly partial struct failureΔshapeOf<T> : failureΔshape<T> where T : failure { public static nint Code(T self) => self.Code(); public static @string Error(T self) => self.Error(); }
    internal readonly partial struct inline_TΔshapeOf<T> : inline_TΔshape<T> where T : inline_T { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct less_TΔshapeOf<TΔself, T> : less_TΔshape<TΔself, T> where TΔself : less_T<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    internal readonly partial struct namerΔshapeOf<T> : namerΔshape<T> where T : namer { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct pжeqInline_TΔshape : eqInline_TΔshape<ж<p>, ж<p>> { public static bool Equal(ж<p> self, ж<p> p0) => self.Equal(p0); }
    internal readonly partial struct pжequalLesserΔshape : equalLesserΔshape<ж<p>, ж<p>> { public static bool Less(ж<p> self, ж<p> p0) => self.Less(p0); }
    internal readonly partial struct pжequalerΔshape : equalerΔshape<ж<p>, ж<p>> { public static bool Equal(ж<p> self, ж<p> p0) => self.Equal(p0); }
    internal readonly partial struct pжfmtꓸStringerΔshape : fmtꓸStringerΔshape<ж<p>> { public static @string String(ж<p> self) => self.String(); }
    internal readonly partial struct pжinline_TΔshape : inline_TΔshape<ж<p>> { public static @string Name(ж<p> self) => self.Name(); }
    internal readonly partial struct pжless_TΔshape : less_TΔshape<ж<p>, ж<p>> { public static bool Less(ж<p> self, ж<p> p0) => self.Less(p0); }
    internal readonly partial struct pжnamerΔshape : namerΔshape<ж<p>> { public static @string Name(ж<p> self) => self.Name(); }
    internal readonly partial struct pжsorted_EΔshape : sorted_EΔshape<ж<p>, ж<p>> { public static bool Less(ж<p> self, ж<p> p0) => self.Less(p0); }
    internal readonly partial struct sorted_EΔshapeOf<T, E> : sorted_EΔshape<T, E> where T : sorted_E<E> { public static bool Less(T self, E p0) => self.Less(p0); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public interface ioꓸReaderΔshape<T> { static abstract (nint, error) Read(T self, slice<byte> p); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    public readonly partial struct ioꓸReaderΔshapeOf<T> : ioꓸReaderΔshape<T> where T : io_package.Reader { public static (nint, error) Read(T self, slice<byte> p) => self.Read(p); }
    public readonly partial struct stringsꓸReaderжioꓸReaderΔshape : ioꓸReaderΔshape<ж<global::go.strings_package.Reader>> { public static (nint, error) Read(ж<global::go.strings_package.Reader> self, slice<byte> p) => self.Read(p); }
    // </ShapeWitnesses>
}
