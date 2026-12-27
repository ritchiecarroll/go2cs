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
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(@file))]
[assembly: GoFieldAccess(typeof(box<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABYmgoLYooKUlILYgpTApMKigqamwoKilAAICsCAosKClKaCgoKCgoKCgoKCgoKCgoKCgoI=")]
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
    internal partial interface both<T> {}
    internal partial interface sizer<T> {}
    internal partial struct @file {}
    [GoValueClone("e")] internal partial struct box<E> {}
    internal partial struct dir {}
    [GoTypeArgs("T")] internal partial struct list<T, TΔboth> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface bothΔshape<TΔself, T> : sizerΔshape<TΔself, T> { static abstract @string name(TΔself self); }
    internal interface sizerΔshape<TΔself, T> { static abstract nint size(TΔself self); }
    internal readonly partial struct @fileжbothΔshape : bothΔshape<ж<@file>, ж<@file>> { public static @string name(ж<@file> self) => self.name(); public static nint size(ж<@file> self) => self.size(); }
    internal readonly partial struct @fileжsizerΔshape : sizerΔshape<ж<@file>, ж<@file>> { public static nint size(ж<@file> self) => self.size(); }
    internal readonly partial struct bothΔshapeOf<TΔself, T> : bothΔshape<TΔself, T> where TΔself : both<T> { public static @string name(TΔself self) => self.name(); public static nint size(TΔself self) => self.size(); }
    internal readonly partial struct boxжbothΔshape<E> : bothΔshape<ж<box<E>>, ж<box<E>>> { public static @string name(ж<box<E>> self) => self.name(); public static nint size(ж<box<E>> self) => self.size(); }
    internal readonly partial struct boxжsizerΔshape<E> : sizerΔshape<ж<box<E>>, ж<box<E>>> { public static nint size(ж<box<E>> self) => self.size(); }
    internal readonly partial struct dirжbothΔshape : bothΔshape<ж<dir>, ж<dir>> { public static @string name(ж<dir> self) => self.name(); public static nint size(ж<dir> self) => self.size(); }
    internal readonly partial struct dirжsizerΔshape : sizerΔshape<ж<dir>, ж<dir>> { public static nint size(ж<dir> self) => self.size(); }
    internal readonly partial struct sizerΔshapeOf<TΔself, T> : sizerΔshape<TΔself, T> where TΔself : sizer<T> { public static nint size(TΔself self) => self.size(); }
    // </ShapeWitnesses>
}
