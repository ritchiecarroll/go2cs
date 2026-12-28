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
using static go.AliasConstraintHandedOn.lib_package;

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
[assembly: GoDynamicTypeLift("696e746572666163657b4944282920696e743b20416c696173436f6e73747261696e7448616e6465644f6e2f6c69622e4e616d65647d", "Wideᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b4944282920696e743b204d657373616765282920737472696e677d", "Wideᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d657373616765282920737472696e677d", "Messagerᴛ1")]
[assembly: GoTypeAlias("Again", "go.AliasConstraintHandedOn.lib_package.Messagerᴛ1")]
[assembly: GoTypeAlias("Messager", "go.AliasConstraintHandedOn.lib_package.Messagerᴛ1")]
[assembly: GoTypeAlias("Wide", "go.AliasConstraintHandedOn.lib_package.Wideᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ACM6ooKCqKKCpqKCgpSmwoKUpsKClKiQgpCCoqiigoKmkA==")]
// </GoSourcePositionMaps>

namespace go.AliasConstraintHandedOn;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Entity {}
    public partial interface Messagerᴛ1 {}
    public partial interface Named {}
    public partial interface Spelled {}
    public partial interface Wideᴛ1 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface EntityΔshape<T> { static abstract nint ID(T self); static abstract @string Message(T self); }
    public interface HolderΔshape<TΔself, T> { static abstract T Get(TΔself self); }
    public interface MessagerΔshape<T> { static abstract @string Message(T self); }
    public interface NamedΔshape<T> { static abstract @string Message(T self); }
    public interface SpelledΔshape<T> { static abstract nint ID(T self); static abstract @string Message(T self); }
    public interface WideΔshape<T> : NamedΔshape<T> { static abstract nint ID(T self); }
    public readonly partial struct EntityΔshapeDyn<T> : EntityΔshape<T> { static global::System.Func<T, nint> ᴛID; public static nint ID(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛID, typeof(T), "ID")(self); static global::System.Func<T, @string> ᴛMessage; public static @string Message(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛMessage, typeof(T), "Message")(self); }
    public readonly partial struct EntityΔshapeOf<T> : EntityΔshape<T> where T : Entity { public static nint ID(T self) => self.ID(); public static @string Message(T self) => self.Message(); }
    public readonly partial struct HolderΔshapeDyn<TΔself, T> : HolderΔshape<TΔself, T> { static global::System.Func<TΔself, T> ᴛGet; public static T Get(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGet, typeof(TΔself), "Get")(self); }
    public readonly partial struct MessagerΔshapeDyn<T> : MessagerΔshape<T> { static global::System.Func<T, @string> ᴛMessage; public static @string Message(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛMessage, typeof(T), "Message")(self); }
    public readonly partial struct MessagerΔshapeOf<T> : MessagerΔshape<T> where T : Messager { public static @string Message(T self) => self.Message(); }
    public readonly partial struct MessagerΔshapeViaEntity<T, W> : MessagerΔshape<T> where W : struct, EntityΔshape<T> { public static @string Message(T self) => W.Message(self); }
    public readonly partial struct MessagerΔshapeViaSpelled<T, W> : MessagerΔshape<T> where W : struct, SpelledΔshape<T> { public static @string Message(T self) => W.Message(self); }
    public readonly partial struct NamedΔshapeDyn<T> : NamedΔshape<T> { static global::System.Func<T, @string> ᴛMessage; public static @string Message(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛMessage, typeof(T), "Message")(self); }
    public readonly partial struct NamedΔshapeOf<T> : NamedΔshape<T> where T : Named { public static @string Message(T self) => self.Message(); }
    public readonly partial struct SpelledΔshapeDyn<T> : SpelledΔshape<T> { static global::System.Func<T, nint> ᴛID; public static nint ID(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛID, typeof(T), "ID")(self); static global::System.Func<T, @string> ᴛMessage; public static @string Message(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛMessage, typeof(T), "Message")(self); }
    public readonly partial struct SpelledΔshapeOf<T> : SpelledΔshape<T> where T : Spelled { public static nint ID(T self) => self.ID(); public static @string Message(T self) => self.Message(); }
    public readonly partial struct WideΔshapeDyn<T> : WideΔshape<T> { static global::System.Func<T, nint> ᴛID; public static nint ID(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛID, typeof(T), "ID")(self); static global::System.Func<T, @string> ᴛMessage; public static @string Message(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛMessage, typeof(T), "Message")(self); }
    public readonly partial struct WideΔshapeOf<T> : WideΔshape<T> where T : Wide { public static nint ID(T self) => self.ID(); public static @string Message(T self) => self.Message(); }
    // </ShapeWitnesses>
}
