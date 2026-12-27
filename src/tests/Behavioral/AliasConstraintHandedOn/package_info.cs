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
global using libꓸMessager = go.AliasConstraintHandedOn.lib_package.Messagerᴛ1;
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
[assembly: GoDynamicTypeLift("696e746572666163657b416c696173436f6e73747261696e7448616e6465644f6e2e706572736f6e3b20666d742e537472696e6765727d", "wideᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<user, go.AliasConstraintHandedOn.lib_package.Entity>(Pointer = true)]
[assembly: GoImplement<user, go.AliasConstraintHandedOn.lib_package.Messagerᴛ1>(Pointer = true)]
[assembly: GoImplement<user, person>(Pointer = true)]
[assembly: GoImplement<val, go.AliasConstraintHandedOn.lib_package.Entity>]
[assembly: GoImplement<val, go.AliasConstraintHandedOn.lib_package.Messagerᴛ1>]
[assembly: GoImplement<val, wideᴛ1>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AA8cgriCgoIADBjCgpSUwoKUlJCCkJSigqaigqiygoKUgpKgtIKCgoKCgoKCsJCS0JCQkrCQkrCQkoKg", "67-67:1;77-77:1;77-77:2;78-78:3;78-78:4;78-78:5;79-79:6;79-79:7;80-80:8;80-80:9;82-82:10")]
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
    internal partial interface person {}
    internal partial interface wideᴛ1 {}
    internal partial struct user {}
    internal partial struct val {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸAliasConstraintHandedOnꓸlib() => builtin.initPackage(typeof(AliasConstraintHandedOn.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface personΔshape<T> { static abstract nint ID(T self); static abstract @string Message(T self); }
    internal interface speakerΔshape<T> { static abstract @string Message(T self); }
    internal interface wideΔshape<T> : personΔshape<T> { static abstract @string String(T self); }
    internal readonly partial struct personΔshapeOf<T> : personΔshape<T> where T : person { public static nint ID(T self) => self.ID(); public static @string Message(T self) => self.Message(); }
    internal readonly partial struct speakerΔshapeDyn<T> : speakerΔshape<T> { static global::System.Func<T, @string> ᴛMessage; public static @string Message(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛMessage, typeof(T), "Message")(self); }
    internal readonly partial struct speakerΔshapeOf<T> : speakerΔshape<T> where T : speaker { public static @string Message(T self) => self.Message(); }
    internal readonly partial struct speakerΔshapeViaperson<T, W> : speakerΔshape<T> where W : struct, personΔshape<T> { public static @string Message(T self) => W.Message(self); }
    internal readonly partial struct userжpersonΔshape : personΔshape<ж<user>> { public static nint ID(ж<user> self) => self.ID(); public static @string Message(ж<user> self) => self.Message(); }
    internal readonly partial struct userжwideΔshape : wideΔshape<ж<user>> { public static nint ID(ж<user> self) => self.ID(); public static @string Message(ж<user> self) => self.Message(); public static @string String(ж<user> self) => self.String(); }
    internal readonly partial struct wideΔshapeOf<T> : wideΔshape<T> where T : wide { public static nint ID(T self) => self.ID(); public static @string Message(T self) => self.Message(); public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}
