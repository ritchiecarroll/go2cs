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
[assembly: GoImplement<user, entity>(Pointer = true)]
[assembly: GoImplement<user, go.WitnessOfAForeignEmbed.lib_package.Entity>(Pointer = true)]
[assembly: GoImplement<val, entity>]
[assembly: GoImplement<val, go.WitnessOfAForeignEmbed.lib_package.Entity>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(fail))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA0egriC2IKCgu6CgpaggpD+sAAUIJTCgpSUkJLAosKClJTCgpSUopSQgpCUgoKCgoKmgoKCgoKCooKCgoI=")]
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
    internal partial interface both {}
    internal partial interface entity {}
    internal partial interface failure {}
    internal partial interface named {}
    internal partial interface person {}
    internal partial struct fail {}
    internal partial struct item {}
    internal partial struct user {}
    internal partial struct val {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessOfAForeignEmbedꓸdeep() => builtin.initPackage(typeof(WitnessOfAForeignEmbed.deep_package));
    [GoInit] internal static void initᴛᴛimportꓸWitnessOfAForeignEmbedꓸlib() => builtin.initPackage(typeof(WitnessOfAForeignEmbed.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface bothΔshape<T> : fmtꓸStringerΔshape<T> { static abstract nint ID(T self); static abstract @string Show(T self); }
    internal interface entityΔshape<T> : fmtꓸStringerΔshape<T> { static abstract nint ID(T self); }
    internal interface failureΔshape<T> : errorΔshape<T> { static abstract nint Code(T self); }
    internal interface namedΔshape<T> { static abstract @string Name(T self); }
    internal interface personΔshape<T> : namedΔshape<T> { static abstract nint ID(T self); }
    internal readonly partial struct bothΔshapeOf<T> : bothΔshape<T> where T : both { public static nint ID(T self) => self.ID(); public static @string Show(T self) => self.Show(); public static @string String(T self) => self.String(); }
    internal readonly partial struct entityΔshapeOf<T> : entityΔshape<T> where T : entity { public static nint ID(T self) => self.ID(); public static @string String(T self) => self.String(); }
    internal readonly partial struct failureΔshapeOf<T> : failureΔshape<T> where T : failure { public static nint Code(T self) => self.Code(); public static @string Error(T self) => self.Error(); }
    internal readonly partial struct failжfailureΔshape : failureΔshape<ж<fail>> { public static nint Code(ж<fail> self) => self.Code(); public static @string Error(ж<fail> self) => self.Error(); }
    internal readonly partial struct itemжbothΔshape : bothΔshape<ж<item>> { public static nint ID(ж<item> self) => self.ID(); public static @string Show(ж<item> self) => self.Show(); public static @string String(ж<item> self) => self.String(); }
    internal readonly partial struct itemжdeepꓸTitledΔshape : deepꓸTitledΔshape<ж<item>> { public static @string String(ж<item> self) => self.String(); public static @string Title(ж<item> self) => self.Title(); }
    internal readonly partial struct namedΔshapeOf<T> : namedΔshape<T> where T : named { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct personΔshapeOf<T> : personΔshape<T> where T : person { public static nint ID(T self) => self.ID(); public static @string Name(T self) => self.Name(); }
    internal readonly partial struct userжentityΔshape : entityΔshape<ж<user>> { public static nint ID(ж<user> self) => self.ID(); public static @string String(ж<user> self) => self.String(); }
    internal readonly partial struct userжpersonΔshape : personΔshape<ж<user>> { public static nint ID(ж<user> self) => self.ID(); public static @string Name(ж<user> self) => self.Name(); }
    public interface deepꓸTitledΔshape<T> : fmtꓸStringerΔshape<T> { static abstract @string Title(T self); }
    public interface errorΔshape<T> { static abstract @string Error(T self); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct deepꓸTitledΔshapeOf<T> : deepꓸTitledΔshape<T> where T : WitnessOfAForeignEmbed.deep_package.Titled { public static @string String(T self) => self.String(); public static @string Title(T self) => self.Title(); }
    public readonly partial struct errorΔshapeOf<T> : errorΔshape<T> where T : error { public static @string Error(T self) => self.Error(); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}
