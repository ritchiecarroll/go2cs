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
global using libꓸGauge = go.AliasOverHiddenWitness.lib_package.gauge;
global using libꓸInt8Flag = go.AliasOverHiddenWitness.lib_package.FlagBase<sbyte, go.AliasOverHiddenWitness.lib_package.IntegerConfig, go.AliasOverHiddenWitness.lib_package.intValue<sbyte>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.intValue<sbyte>, sbyte, go.AliasOverHiddenWitness.lib_package.IntegerConfig>>;
global using libꓸIntFlag = go.AliasOverHiddenWitness.lib_package.FlagBase<nint, go.AliasOverHiddenWitness.lib_package.IntegerConfig, go.AliasOverHiddenWitness.lib_package.intValue<nint>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.intValue<nint>, nint, go.AliasOverHiddenWitness.lib_package.IntegerConfig>>;
global using libꓸStringFlag = go.AliasOverHiddenWitness.lib_package.FlagBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>;
global using libꓸStringSlice = go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>;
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
[assembly: GoTypeAlias("Tag", "go.AliasOverHiddenWitness.lib_package.FlagBase<go.slice<go.@string>, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>, go.slice<go.@string>, go.AliasOverHiddenWitness.lib_package.StringConfig>>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(go.AliasOverHiddenWitness.lib_package.FlagBase<,,,>), typeof(go.AliasOverHiddenWitness.lib_package.Flag), Pointer = true)]
[assembly: GoImplement<go.AliasOverHiddenWitness.lib_package.gauge, shower>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(box<,>))]
[assembly: GoFieldAccess(typeof(command))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABEkooKCpqagpIKUpKSUpoIABBKClIKCgoKCqIKCgpSClIKU")]
[assembly: GoPositionMap("pairs.go", "pairs.cs", "ABgokJSygoKmwoKClKaQlIKClIKClA==")]
// </GoSourcePositionMaps>

namespace go;

using go.AliasOverHiddenWitness;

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
    internal partial interface setter<T> {}
    internal partial interface shower {}
    [GoTypeArgs("T")] [GoValueClone("v")] internal partial struct box<T, TΔshower> {}
    [GoBoxViews] internal partial struct command {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸAliasOverHiddenWitnessꓸlib() => builtin.initPackage(typeof(AliasOverHiddenWitness.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface setterΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }
    internal interface showerΔshape<T> { static abstract @string Show(T self); }
    internal readonly partial struct libꓸgaugeжsetterΔshape : setterΔshape<ж<global::go.AliasOverHiddenWitness.lib_package.gauge>, libꓸGauge> { public static void Set(ж<global::go.AliasOverHiddenWitness.lib_package.gauge> self, @string p0) => self.Set(p0); }
    internal readonly partial struct libꓸgaugeжshowerΔshape : showerΔshape<ж<global::go.AliasOverHiddenWitness.lib_package.gauge>> { public static @string Show(ж<global::go.AliasOverHiddenWitness.lib_package.gauge> self) => global::go.GoReflect.ValueMethodRecv(self, "Show").Show(); }
    internal readonly partial struct libꓸgaugeᴠshowerΔshape : showerΔshape<global::go.AliasOverHiddenWitness.lib_package.gauge> { public static @string Show(global::go.AliasOverHiddenWitness.lib_package.gauge self) => self.Show(); }
    internal readonly partial struct libꓸlevelᴠshowerΔshape : showerΔshape<global::go.AliasOverHiddenWitness.lib_package.level> { public static @string Show(global::go.AliasOverHiddenWitness.lib_package.level self) => self.Show(); }
    internal readonly partial struct setterΔshapeOf<TΔself, T> : setterΔshape<TΔself, T> where TΔself : setter<T> { public static void Set(TΔself self, @string p0) => self.Set(p0); }
    internal readonly partial struct showerΔshapeOf<T> : showerΔshape<T> where T : shower { public static @string Show(T self) => self.Show(); }
    // </ShapeWitnesses>
}
