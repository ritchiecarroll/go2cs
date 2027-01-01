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
using dec = go.ForeignTermMethodConstraint.dec_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b466f726569676e5465726d4d6574686f64436f6e73747261696e742e696e74733b20466f726569676e5465726d4d6574686f64436f6e73747261696e742f6465632e4e616d65647d", "mixed_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b54657874282920737472696e673b20466f726569676e5465726d4d6574686f64436f6e73747261696e742f6e756d2e446179207c207e696e7436347d", "days_T")]
[assembly: GoInlineConstraintLift("apply", 0, "column_T")]
[assembly: GoInlineConstraintLift("base", 0, "base_T")]
[assembly: GoInlineConstraintLift("column", 0, "column_T")]
[assembly: GoInlineConstraintLift("days", 0, "days_T")]
[assembly: GoInlineConstraintLift("equal", 0, "base_T")]
[assembly: GoInlineConstraintLift("key", 1, "vec_T")]
[assembly: GoInlineConstraintLift("mixed", 0, "mixed_T")]
[assembly: GoInlineConstraintLift("newBase", 0, "base_T")]
[assembly: GoInlineConstraintLift("newVec", 0, "vec_T")]
[assembly: GoInlineConstraintLift("scale", 0, "scale_T")]
[assembly: GoInlineConstraintLift("scaleAll", 1, "scale_T")]
[assembly: GoInlineConstraintLift("show", 0, "show_T")]
[assembly: GoInlineConstraintLift("total", 0, "days_T")]
[assembly: GoInlineConstraintLift("vec", 0, "vec_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Own), typeof(go.ForeignTermMethodConstraint.dec_package.Shown<Own>))]
[assembly: GoImplement(typeof(Own), typeof(go.ForeignTermMethodConstraint.dec_package.Twice_T<Own>))]
[assembly: GoImplement(typeof(Own), typeof(mixed_T<Own>))]
[assembly: GoImplement(typeof(stamp), typeof(days_T<stamp>))]
[assembly: GoImplement(typeof(stamp), typeof(texter<stamp>))]
[assembly: GoImplement<Own, scale_T<Own>>]
[assembly: GoImplement<main_package.meters, main_package.base_T<main_package.meters>>]
[assembly: GoImplement<span, base_T<span>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(@base<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("local.go", "local.cs", "ABgggoKC2AAPFMiCgqaQlMKClKbYgoKmqoKCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "AAoYgoIADw7YptKClAAKCPqCAAkGuAAJBsiCgpSmoJSgAA0KuAAJFNDIgoKCgoKCgoKCgoKCgoI=")]
[assembly: GoPositionMap("third.go", "third.cs", "ABkosoKClKagABASlNKClAAJBuiSooKUqOiCgqYADxSwtLCApIKSkoKCgqKCgoKCgoKCgoKCgg==")]
// </GoSourcePositionMaps>

namespace go;

using go.ForeignTermMethodConstraint;
using static go.main_package;
using dec = go.ForeignTermMethodConstraint.dec_package;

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
    internal partial interface apply_type<T> {}
    internal partial interface base_T<T> {}
    internal partial interface column_T<T> {}
    internal partial interface days_T<ΔT> {}
    internal partial interface ints<ΔT> {}
    internal partial interface mixed_T<ΔT> {}
    internal partial interface scaleAll_type<T> {}
    internal partial interface scale_T<T> {}
    internal partial interface show_T<T> {}
    internal partial interface sum<T> {}
    internal partial interface texter<ΔT> {}
    internal partial interface units<ΔT> {}
    internal partial interface vec_T<T> {}
    [GoBoxViews] internal partial struct @base<T> {}
    [GoTypeArgs("T")] internal partial struct column<T, TΔcolumn_T> {}
    [GoTypeArgs("T")] internal partial struct days<T, TΔdays_T> {}
    internal partial struct ds {}
    internal partial struct head {}
    [GoTypeArgs("K", "V")] internal partial struct key<K, V, VΔvec_T> {}
    internal partial struct meters {}
    [GoTypeArgs("T")] internal partial struct shelf<T, TΔtexter> {}
    internal partial struct span {}
    internal partial struct stamp {}
    [GoTypeArgs("T")] internal partial struct vec<T, TΔvec_T> {}
    public partial struct Own {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignTermMethodConstraintꓸarr() => builtin.initPackage(typeof(ForeignTermMethodConstraint.arr_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignTermMethodConstraintꓸdec() => builtin.initPackage(typeof(ForeignTermMethodConstraint.dec_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignTermMethodConstraintꓸnum() => builtin.initPackage(typeof(ForeignTermMethodConstraint.num_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface column_TΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); static abstract bool Less(TΔself self, T p0); static abstract @string ΔToString(TΔself self, int32 p0); }
    internal interface days_TΔshape<T> { static abstract @string Text(T self); }
    internal interface mixed_TΔshape<T> { static abstract @string Name(T self); }
    internal interface scale_TΔshape<TΔself, T> { static abstract T Scale(TΔself self, nint n); }
    internal interface show_TΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); static abstract @string Name(TΔself self); static abstract nint Sign(TΔself self); }
    internal interface texterΔshape<T> { static abstract @string Text(T self); }
    internal interface vec_TΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); static abstract nint Sign(TΔself self); }
    internal readonly partial struct column_TΔshapeOf<TΔself, T> : column_TΔshape<TΔself, T> where TΔself : column_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static bool Less(TΔself self, T p0) => self.Less(p0); public static @string ΔToString(TΔself self, int32 p0) => self.ΔToString(p0); }
    internal readonly partial struct days_TΔshapeOf<T> : days_TΔshape<T> where T : days_T<T> { public static @string Text(T self) => self.Text(); }
    internal readonly partial struct decꓸD32ᴠcolumn_TΔshape : column_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.D32, global::go.ForeignTermMethodConstraint.dec_package.D32> { public static global::go.ForeignTermMethodConstraint.dec_package.D32 Add(global::go.ForeignTermMethodConstraint.dec_package.D32 self, global::go.ForeignTermMethodConstraint.dec_package.D32 p0) => self.Add(p0); public static bool Less(global::go.ForeignTermMethodConstraint.dec_package.D32 self, global::go.ForeignTermMethodConstraint.dec_package.D32 p0) => self.Less(p0); public static @string ΔToString(global::go.ForeignTermMethodConstraint.dec_package.D32 self, int32 p0) => self.ΔToString(p0); }
    internal readonly partial struct decꓸD32ᴠmixed_TΔshape : mixed_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.D32> { public static @string Name(global::go.ForeignTermMethodConstraint.dec_package.D32 self) => self.Name(); }
    internal readonly partial struct decꓸD32ᴠscale_TΔshape : scale_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.D32, global::go.ForeignTermMethodConstraint.dec_package.D32> { public static global::go.ForeignTermMethodConstraint.dec_package.D32 Scale(global::go.ForeignTermMethodConstraint.dec_package.D32 self, nint n) => self.Scale(n); }
    internal readonly partial struct decꓸD32ᴠshow_TΔshape : show_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.D32, global::go.ForeignTermMethodConstraint.dec_package.D32> { public static global::go.ForeignTermMethodConstraint.dec_package.D32 Add(global::go.ForeignTermMethodConstraint.dec_package.D32 self, global::go.ForeignTermMethodConstraint.dec_package.D32 p0) => self.Add(p0); public static @string Name(global::go.ForeignTermMethodConstraint.dec_package.D32 self) => self.Name(); public static nint Sign(global::go.ForeignTermMethodConstraint.dec_package.D32 self) => self.Sign(); }
    internal readonly partial struct decꓸD32ᴠvec_TΔshape : vec_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.D32, global::go.ForeignTermMethodConstraint.dec_package.D32> { public static global::go.ForeignTermMethodConstraint.dec_package.D32 Add(global::go.ForeignTermMethodConstraint.dec_package.D32 self, global::go.ForeignTermMethodConstraint.dec_package.D32 p0) => self.Add(p0); public static nint Sign(global::go.ForeignTermMethodConstraint.dec_package.D32 self) => self.Sign(); }
    internal readonly partial struct decꓸD64ᴠshow_TΔshape : show_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.D64, global::go.ForeignTermMethodConstraint.dec_package.D64> { public static global::go.ForeignTermMethodConstraint.dec_package.D64 Add(global::go.ForeignTermMethodConstraint.dec_package.D64 self, global::go.ForeignTermMethodConstraint.dec_package.D64 p0) => self.Add(p0); public static @string Name(global::go.ForeignTermMethodConstraint.dec_package.D64 self) => self.Name(); public static nint Sign(global::go.ForeignTermMethodConstraint.dec_package.D64 self) => self.Sign(); }
    internal readonly partial struct decꓸD64ᴠvec_TΔshape : vec_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.D64, global::go.ForeignTermMethodConstraint.dec_package.D64> { public static global::go.ForeignTermMethodConstraint.dec_package.D64 Add(global::go.ForeignTermMethodConstraint.dec_package.D64 self, global::go.ForeignTermMethodConstraint.dec_package.D64 p0) => self.Add(p0); public static nint Sign(global::go.ForeignTermMethodConstraint.dec_package.D64 self) => self.Sign(); }
    internal readonly partial struct decꓸPairᴠshow_TΔshape : show_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.Pair, global::go.ForeignTermMethodConstraint.dec_package.Pair> { public static global::go.ForeignTermMethodConstraint.dec_package.Pair Add(global::go.ForeignTermMethodConstraint.dec_package.Pair self, global::go.ForeignTermMethodConstraint.dec_package.Pair p0) => self.Add(p0); public static @string Name(global::go.ForeignTermMethodConstraint.dec_package.Pair self) => self.Name(); public static nint Sign(global::go.ForeignTermMethodConstraint.dec_package.Pair self) => self.Sign(); }
    internal readonly partial struct decꓸPairᴠvec_TΔshape : vec_TΔshape<global::go.ForeignTermMethodConstraint.dec_package.Pair, global::go.ForeignTermMethodConstraint.dec_package.Pair> { public static global::go.ForeignTermMethodConstraint.dec_package.Pair Add(global::go.ForeignTermMethodConstraint.dec_package.Pair self, global::go.ForeignTermMethodConstraint.dec_package.Pair p0) => self.Add(p0); public static nint Sign(global::go.ForeignTermMethodConstraint.dec_package.Pair self) => self.Sign(); }
    internal readonly partial struct mixed_TΔshapeOf<T> : mixed_TΔshape<T> where T : mixed_T<T> { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct numꓸDayᴠdays_TΔshape : days_TΔshape<global::go.ForeignTermMethodConstraint.num_package.Day> { public static @string Text(global::go.ForeignTermMethodConstraint.num_package.Day self) => self.Text(); }
    internal readonly partial struct numꓸDayᴠtexterΔshape : texterΔshape<global::go.ForeignTermMethodConstraint.num_package.Day> { public static @string Text(global::go.ForeignTermMethodConstraint.num_package.Day self) => self.Text(); }
    internal readonly partial struct numꓸNumᴠcolumn_TΔshape : column_TΔshape<global::go.ForeignTermMethodConstraint.num_package.Num, global::go.ForeignTermMethodConstraint.num_package.Num> { public static global::go.ForeignTermMethodConstraint.num_package.Num Add(global::go.ForeignTermMethodConstraint.num_package.Num self, global::go.ForeignTermMethodConstraint.num_package.Num p0) => self.Add(p0); public static bool Less(global::go.ForeignTermMethodConstraint.num_package.Num self, global::go.ForeignTermMethodConstraint.num_package.Num p0) => self.Less(p0); public static @string ΔToString(global::go.ForeignTermMethodConstraint.num_package.Num self, int32 p0) => self.ΔToString(p0); }
    internal readonly partial struct scale_TΔshapeOf<TΔself, T> : scale_TΔshape<TΔself, T> where TΔself : scale_T<T> { public static T Scale(TΔself self, nint n) => self.Scale(n); }
    internal readonly partial struct show_TΔshapeOf<TΔself, T> : show_TΔshape<TΔself, T> where TΔself : show_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static @string Name(TΔself self) => self.Name(); public static nint Sign(TΔself self) => self.Sign(); }
    internal readonly partial struct texterΔshapeOf<T> : texterΔshape<T> where T : texter<T> { public static @string Text(T self) => self.Text(); }
    internal readonly partial struct vec_TΔshapeOf<TΔself, T> : vec_TΔshape<TΔself, T> where TΔself : vec_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static nint Sign(TΔself self) => self.Sign(); }
    public interface decꓸAllΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); static abstract nint Sign(TΔself self); }
    public interface decꓸShownΔshape<T> { static abstract @string Name(T self); }
    public readonly partial struct decꓸAllΔshapeOf<TΔself, T> : decꓸAllΔshape<TΔself, T> where TΔself : ForeignTermMethodConstraint.dec_package.All<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static nint Sign(TΔself self) => self.Sign(); }
    public readonly partial struct decꓸD32ᴠdecꓸAllΔshape : decꓸAllΔshape<global::go.ForeignTermMethodConstraint.dec_package.D32, global::go.ForeignTermMethodConstraint.dec_package.D32> { public static global::go.ForeignTermMethodConstraint.dec_package.D32 Add(global::go.ForeignTermMethodConstraint.dec_package.D32 self, global::go.ForeignTermMethodConstraint.dec_package.D32 p0) => self.Add(p0); public static nint Sign(global::go.ForeignTermMethodConstraint.dec_package.D32 self) => self.Sign(); }
    public readonly partial struct decꓸD64ᴠdecꓸShownΔshape : decꓸShownΔshape<global::go.ForeignTermMethodConstraint.dec_package.D64> { public static @string Name(global::go.ForeignTermMethodConstraint.dec_package.D64 self) => self.Name(); }
    public readonly partial struct decꓸPairᴠdecꓸAllΔshape : decꓸAllΔshape<global::go.ForeignTermMethodConstraint.dec_package.Pair, global::go.ForeignTermMethodConstraint.dec_package.Pair> { public static global::go.ForeignTermMethodConstraint.dec_package.Pair Add(global::go.ForeignTermMethodConstraint.dec_package.Pair self, global::go.ForeignTermMethodConstraint.dec_package.Pair p0) => self.Add(p0); public static nint Sign(global::go.ForeignTermMethodConstraint.dec_package.Pair self) => self.Sign(); }
    public readonly partial struct decꓸShownΔshapeOf<T> : decꓸShownΔshape<T> where T : ForeignTermMethodConstraint.dec_package.Shown<T> { public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.vec<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛvec;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛvec {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static T /*s*/ sum<T, TΔvec_T>(this ref vec<T, TΔvec_T> v) where T : /* dec.Types = D32 | D64 | Pair */ new() where TΔvec_T : struct, vec_TΔshape<T, T> => main_package.sum⁔<T, TΔvec_T>(ref v);
}
// </MethodForwarders>
