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
[assembly: GoDynamicTypeLift("696e746572666163657b54657874282920737472696e673b20466f726569676e5465726d4d6574686f64436f6e73747261696e742f6e756d2e446179207c207e696e7436347d", "days_T")]
[assembly: GoInlineConstraintLift("days", 0, "days_T")]
[assembly: GoInlineConstraintLift("total", 0, "total_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Own), typeof(go.ForeignTermMethodConstraint.dec_package.Shown<Own>))]
[assembly: GoImplement(typeof(Own), typeof(go.ForeignTermMethodConstraint.dec_package.Twice_T<Own>))]
[assembly: GoImplement(typeof(go.ForeignTermMethodConstraint.num_package.Num), typeof(go.ForeignTermMethodConstraint.dec_package.Printed<go.ForeignTermMethodConstraint.num_package.Num>))]
[assembly: GoImplement(typeof(stamp), typeof(days_T<stamp>))]
[assembly: GoImplement(typeof(stamp), typeof(texter<stamp>))]
[assembly: GoImplement(typeof(stamp), typeof(total_T<stamp>))]
[assembly: GoImplement<Own, go.ForeignTermMethodConstraint.dec_package.Named>]
[assembly: GoImplement<Own, go.ForeignTermMethodConstraint.dec_package.Scaled<Own>>]
[assembly: GoImplement<Own, go.ForeignTermMethodConstraint.dec_package.less<Own>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.dec_package.D32, go.ForeignTermMethodConstraint.dec_package.All<go.ForeignTermMethodConstraint.dec_package.D32>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.dec_package.D32, go.ForeignTermMethodConstraint.dec_package.Num<go.ForeignTermMethodConstraint.dec_package.D32>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.dec_package.D32, go.ForeignTermMethodConstraint.dec_package.Scaled<go.ForeignTermMethodConstraint.dec_package.D32>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.dec_package.D32, go.ForeignTermMethodConstraint.dec_package.Total_T<go.ForeignTermMethodConstraint.dec_package.D32>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.dec_package.D32, go.ForeignTermMethodConstraint.dec_package.less<go.ForeignTermMethodConstraint.dec_package.D32>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.dec_package.D64, go.ForeignTermMethodConstraint.dec_package.Num<go.ForeignTermMethodConstraint.dec_package.D64>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.dec_package.Pair, go.ForeignTermMethodConstraint.dec_package.All<go.ForeignTermMethodConstraint.dec_package.Pair>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.dec_package.Pair, go.ForeignTermMethodConstraint.dec_package.Num<go.ForeignTermMethodConstraint.dec_package.Pair>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.num_package.Day, go.ForeignTermMethodConstraint.num_package.Stepper<go.ForeignTermMethodConstraint.num_package.Day>>]
[assembly: GoImplement<go.ForeignTermMethodConstraint.num_package.Week, go.ForeignTermMethodConstraint.num_package.Stepper<go.ForeignTermMethodConstraint.num_package.Week>>]
[assembly: GoImplement<main_package.meters, main_package.sum<main_package.meters>>]
[assembly: GoImplement<span, sum<span>>]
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
[assembly: GoPositionMap("local.go", "local.cs", "ABgggoKC2AAIFMiCgqaQlMKClKbYgoKmqoKCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "AAoYgoL+yKbCgpSoyoKmqKa4goKUppCUkOqoAAgUwMiCgoKCgoKCgoKCgoKCgg==")]
[assembly: GoPositionMap("third.go", "third.cs", "ABIosoKClKagABASlNKClKbokqKClAAICOiCgqYADxSwtLCApIKSkoKCgqKCgoKCgoKCgoKCgg==")]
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
    internal partial interface days_T<ΔT> {}
    internal partial interface ints<ΔT> {}
    internal partial interface sum<T> {}
    internal partial interface texter<ΔT> {}
    internal partial interface total_T<ΔT> {}
    internal partial interface units<ΔT> {}
    [GoBoxViews] internal partial struct @base<T> {}
    [GoTypeArgs("T")] internal partial struct column<T, TΔNumber> {}
    [GoTypeArgs("T")] internal partial struct days<T, TΔdays_T> {}
    internal partial struct ds {}
    internal partial struct head {}
    internal partial struct key<K, V> {}
    internal partial struct meters {}
    [GoTypeArgs("T")] internal partial struct shelf<T, TΔtexter> {}
    internal partial struct span {}
    internal partial struct stamp {}
    internal partial struct vec<T> {}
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
    internal interface days_TΔshape<T> { static abstract @string Text(T self); }
    internal interface texterΔshape<T> { static abstract @string Text(T self); }
    internal interface total_TΔshape<T> { static abstract @string Text(T self); }
    internal readonly partial struct days_TΔshapeOf<T> : days_TΔshape<T> where T : days_T<T> { public static @string Text(T self) => self.Text(); }
    internal readonly partial struct numꓸDayᴠdays_TΔshape : days_TΔshape<global::go.ForeignTermMethodConstraint.num_package.Day> { public static @string Text(global::go.ForeignTermMethodConstraint.num_package.Day self) => self.Text(); }
    internal readonly partial struct numꓸDayᴠtexterΔshape : texterΔshape<global::go.ForeignTermMethodConstraint.num_package.Day> { public static @string Text(global::go.ForeignTermMethodConstraint.num_package.Day self) => self.Text(); }
    internal readonly partial struct numꓸDayᴠtotal_TΔshape : total_TΔshape<global::go.ForeignTermMethodConstraint.num_package.Day> { public static @string Text(global::go.ForeignTermMethodConstraint.num_package.Day self) => self.Text(); }
    internal readonly partial struct texterΔshapeOf<T> : texterΔshape<T> where T : texter<T> { public static @string Text(T self) => self.Text(); }
    internal readonly partial struct total_TΔshapeOf<T> : total_TΔshape<T> where T : total_T<T> { public static @string Text(T self) => self.Text(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.vec<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛvec;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛvec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T /*s*/ sum<T>(this ref vec<T> v) where T : dec.Num<T>, new() => main_package.sum⁔<T>(ref v);
}
// </MethodForwarders>
