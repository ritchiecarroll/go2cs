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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<H, go.ForeignValueSlice.lib_package.Server>]
[assembly: GoImplement<P, go.fmt_package.Stringer>(ConstraintProxy = true)]
[assembly: GoImplement<Text, fmt_package.Stringer>]
[assembly: GoImplement<Text, go.ForeignValueSlice.mid_package.Pass_S>]
[assembly: GoImplement<V, fmt_package.Stringer>]
[assembly: GoImplement<V, go.ForeignValueSlice.lib_package.Inline_S>]
[assembly: GoImplement<V, go.ForeignValueSlice.lib_package.Keyed>]
[assembly: GoImplement<go.ForeignValueSlice.lib_package.HandlerFunc, go.ForeignValueSlice.lib_package.Server>]
[assembly: GoImplement<go.ForeignValueSlice.mid_package.Level, fmt_package.Stringer>]
[assembly: GoImplement<go.ForeignValueSlice.mid_package.Level, go.ForeignValueSlice.lib_package.Keyed>]
[assembly: GoImplement<go.ForeignValueSlice.mid_package.Name, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Duration, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Duration, go.ForeignValueSlice.lib_package.Inline_S>]
[assembly: GoImplement<time_package.Duration, go.ForeignValueSlice.lib_package.Keyed>]
[assembly: GoImplement<time_package.Duration, go.ForeignValueSlice.mid_package.Pass_S>]
[assembly: GoImplement<time_package.Month, fmt_package.Stringer>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABAg2Li4uJSUooKUppSUgoKCgoKClIKCgoKCgoKCgoKCgoKCgpKCkoKCgoKCkpKCgoKWgoKCgoKCgoKogoKSgoKmloKCgoKCgoKCgqY=", "78-78:1;78-78:2;79-79:3;79-79:4;87-87:1;88-88:2;90-90:3;91-91:4;101-101:1")]
// </GoSourcePositionMaps>

namespace go;

using go.ForeignValueSlice;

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
    public partial struct P {}
    public partial struct V {}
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
    [GoInit] internal static void initᴛᴛimportꓸForeignValueSliceꓸlib() => builtin.initPackage(typeof(ForeignValueSlice.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignValueSliceꓸmid() => builtin.initPackage(typeof(ForeignValueSlice.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public readonly partial struct DoubleᴠlibꓸMapperΔshape : ForeignValueSlice.lib_package.MapperΔshape<Double, nint> { public static nint Map(Double self, nint p0) => self.Map(p0); }
    public readonly partial struct HᴠlibꓸServerΔshape : ForeignValueSlice.lib_package.ServerΔshape<H> { public static nint Serve(H self, nint p0) => self.Serve(p0); }
    public readonly partial struct TextᴠlibꓸfmtꓸStringerΔshape : global::go.ForeignValueSlice.lib_package.fmtꓸStringerΔshape<Text> { public static @string String(Text self) => self.String(); }
    public readonly partial struct TextᴠmidꓸPass_SΔshape : ForeignValueSlice.mid_package.Pass_SΔshape<Text> { public static @string String(Text self) => self.String(); }
    public readonly partial struct libꓸHandlerFuncᴠlibꓸServerΔshape : global::go.ForeignValueSlice.lib_package.ServerΔshape<global::go.ForeignValueSlice.lib_package.HandlerFunc> { public static nint Serve(global::go.ForeignValueSlice.lib_package.HandlerFunc self, nint p0) => self.Serve(p0); }
    public readonly partial struct libꓸMapFuncᴠlibꓸMapperΔshape<T> : global::go.ForeignValueSlice.lib_package.MapperΔshape<global::go.ForeignValueSlice.lib_package.MapFunc<T>, T> { public static T Map(global::go.ForeignValueSlice.lib_package.MapFunc<T> self, T p0) => self.Map(p0); }
    public readonly partial struct midꓸNameᴠlibꓸfmtꓸStringerΔshape : global::go.ForeignValueSlice.lib_package.fmtꓸStringerΔshape<global::go.ForeignValueSlice.mid_package.Name> { public static @string String(global::go.ForeignValueSlice.mid_package.Name self) => self.String(); }
    // </ShapeWitnesses>
}
