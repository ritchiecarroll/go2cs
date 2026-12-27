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
[assembly: GoImplement<box, go.WitnessMethodValue.flow_package.Slot>(Pointer = true)]
[assembly: GoImplement<box, slot>(Pointer = true)]
[assembly: GoImplement<row, go.WitnessMethodValue.flow_package.Slot>]
[assembly: GoImplement<row, slot>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABAagoIABhCgorKCgpTqgqIAECCigqy40pKSoqKCkpKkkpKUkoSilLKCgpSUgqaSkoKklJCSkpSCgpSCgqaWoqKylLS0tKS20rKyAAkGgoKoopKykpIADhKUsoKCkoKCkoKUpoKCgoKClJSCgoKCgoKkgpSCgoKCgpSClIKCgpSUgoCSgoKClIKAkoKCgg==", "95-99:1;98-98:1.1;102-102:2;212-217:1;213-213:1.1;219-224:2;220-220:2.1", "147=main.row.Name;148=main.row.Log;149=main.row.Log;150=main.row.Name;151=main.row.Name", "306=Invoke/1/1/5;315=Invoke/1/1/5", "146:17", "142:73,143:9,307:46,308:13,316:46,317:13")]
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
    internal partial interface setter<T> {}
    internal partial interface slot {}
    internal partial struct box {}
    internal partial struct highest {}
    [GoTypeArgs("T")] [GoValueClone("slot")] internal partial struct keep<T, TΔslot> {}
    [GoValueClone("cells")] internal partial struct row {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessMethodValueꓸflow() => builtin.initPackage(typeof(WitnessMethodValue.flow_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface setterΔshape<TΔself, T> { static abstract @string Name(TΔself self); static abstract void Set(TΔself self, @string p0); }
    internal interface slotΔshape<T> { static abstract (@string, nint) Log(T self, @string sep, params global::go.variadic<nint> parts); static abstract @string Name(T self); }
    internal readonly partial struct boxжsetterΔshape : setterΔshape<ж<box>, box> { public static @string Name(ж<box> self) => self.Name(); public static void Set(ж<box> self, @string p0) => self.Set(p0); }
    internal readonly partial struct boxжslotΔshape : slotΔshape<ж<box>> { public static (@string, nint) Log(ж<box> self, @string sep, params global::go.variadic<nint> parts) => self.Log(sep, parts); public static @string Name(ж<box> self) => self.Name(); }
    internal readonly partial struct setterΔshapeOf<TΔself, T> : setterΔshape<TΔself, T> where TΔself : setter<T> { public static @string Name(TΔself self) => self.Name(); public static void Set(TΔself self, @string p0) => self.Set(p0); }
    internal readonly partial struct slotΔshapeOf<T> : slotΔshape<T> where T : slot { public static (@string, nint) Log(T self, @string sep, params global::go.variadic<nint> parts) => self.Log(sep, parts); public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}
