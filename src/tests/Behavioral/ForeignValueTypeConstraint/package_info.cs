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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "here_S")]
[assembly: GoInlineConstraintLift("here", 0, "here_S")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(count), typeof(go.ForeignValueTypeConstraint.lib.hand_package.Number_S<count>))]
[assembly: GoImplement<count, here_S>]
[assembly: GoImplement<fmt_package.Stringer, go.ForeignValueTypeConstraint.lib.hand_package.Written_S>]
[assembly: GoImplement<fmt_package.Stringer, go.ForeignValueTypeConstraint.lib.hand_package.stringish>]
[assembly: GoImplement<go.ForeignValueTypeConstraint.lib_package.HandlerFunc, go.ForeignValueTypeConstraint.lib_package.Server>]
[assembly: GoImplement<go.io.fs_package.File, io_package.Reader>]
[assembly: GoImplement<go.main_package.Func, go.ForeignValueTypeConstraint.lib_package.Server>]
[assembly: GoImplement<go.time_package.Duration, go.fmt_package.Stringer>(ConstraintProxy = true)]
[assembly: GoImplement<later, io_package.Reader>]
[assembly: GoImplement<memory, go.io.fs_package.File>(Pointer = true)]
[assembly: GoImplement<memory, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<memory, later>(Pointer = true)]
[assembly: GoImplement<own, fmt_package.Stringer>]
[assembly: GoImplement<own, here_S>]
[assembly: GoImplement<small, go.ForeignValueTypeConstraint.lib.hand_package.Written_S>]
[assembly: GoImplement<small, go.ForeignValueTypeConstraint.lib.hand_package.big>]
[assembly: GoImplement<small, go.ForeignValueTypeConstraint.lib.hand_package.nested>]
[assembly: GoImplement<small, go.ForeignValueTypeConstraint.lib.hand_package.stringish>]
[assembly: GoImplement<small, go.ForeignValueTypeConstraint.lib.hand_package.wide>]
[assembly: GoImplement<small, go.ForeignValueTypeConstraint.lib.named_package.Namer>]
[assembly: GoImplement<small, here_S>]
[assembly: GoImplement<small, text>]
[assembly: GoImplement<text, go.ForeignValueTypeConstraint.lib.hand_package.Written_S>]
[assembly: GoImplement<text, go.ForeignValueTypeConstraint.lib.hand_package.big>]
[assembly: GoImplement<text, go.ForeignValueTypeConstraint.lib.hand_package.stringish>]
[assembly: GoImplement<text, go.ForeignValueTypeConstraint.lib.hand_package.wide>]
[assembly: GoImplement<time_package.Duration, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Duration, go.ForeignValueTypeConstraint.lib.hand_package.Written_S>]
[assembly: GoImplement<time_package.Duration, go.ForeignValueTypeConstraint.lib.hand_package.stringish>]
[assembly: GoImplement<time_package.Duration, go.ForeignValueTypeConstraint.lib_package.Keyed>]
[assembly: GoImplement<time_package.Duration, here_S>]
[assembly: GoImplement<time_package.Month, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Weekday, fmt_package.Stringer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(box))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("bases.go", "bases.cs", "ABAclJSYgoKCgoKCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "AAseuJSUlIKCgoKCgoKClIKCgoKCgpKCgoKUgoKCgoKCgoKCgoKCgg==", "33-33:1;33-33:2;40-40:3", "", "", "46:15")]
[assembly: GoPositionMap("middle.go", "middle.cs", "AA4c2JaCgoKCkpKCgoKSprjYoAAMEJCWgoKCgoKCgoKCgoKC")]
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
    internal partial interface here_S {}
    internal partial interface later {}
    internal partial interface text {}
    internal partial struct box {}
    internal partial struct count {}
    internal partial struct memory {}
    internal partial struct opt {}
    internal partial struct own {}
    internal partial struct small {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignValueTypeConstraintꓸlib() => builtin.initPackage(typeof(ForeignValueTypeConstraint.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignValueTypeConstraintꓸlibꓸhand() => builtin.initPackage(typeof(ForeignValueTypeConstraint.lib.hand_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignValueTypeConstraintꓸlibꓸmid() => builtin.initPackage(typeof(ForeignValueTypeConstraint.lib.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignValueTypeConstraintꓸlibꓸnamed() => builtin.initPackage(typeof(ForeignValueTypeConstraint.lib.named_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface here_SΔshape<T> { static abstract @string String(T self); }
    internal readonly partial struct here_SΔshapeOf<T> : here_SΔshape<T> where T : here_S { public static @string String(T self) => self.String(); }
    internal readonly partial struct timeꓸDurationᴠhere_SΔshape : here_SΔshape<global::go.time_package.Duration> { public static @string String(global::go.time_package.Duration self) => self.String(); }
    // </ShapeWitnesses>
}
