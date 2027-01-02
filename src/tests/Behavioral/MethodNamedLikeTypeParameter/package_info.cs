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
[assembly: GoImplement(typeof(slot<>), typeof(source<go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<asText, shower<number>>]
[assembly: GoImplement<cell<nint>, named<nint>>]
[assembly: GoImplement<holder<nint>, source<nint>>]
[assembly: GoImplement<number, fmt_package.Stringer>]
[assembly: GoImplement<size, counted>]
[assembly: GoImplement<slot<@string>, source<@string>>(Pointer = true)]
[assembly: GoImplement<table<@string, nint>, store<@string, nint>>(Pointer = true)]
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
[assembly: GoPositionMap("main.go", "main.cs", "AB86kqDq7pSygpSClIKmgoKCpsrIlJSQ/tqU0oKU6IKCpqKAgJIAHCiClKCU0oKClKaCgpSCgpSCgoKClIKUloKCgpSCgoKUgJKCgg==", "102-102:1;166-166:1", "", "", "", "212:40,213:9")]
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
    internal partial interface counted {}
    internal partial interface isSource_type<ΔT> {}
    internal partial interface named<ΔT> {}
    internal partial interface setGetter<ΔT> {}
    internal partial interface setter<ΔT> {}
    internal partial interface shower<ΔT> {}
    internal partial interface source<ΔT> {}
    internal partial interface store<ΔK, ΔV> {}
    internal partial struct asText {}
    [GoValueClone("v")] internal partial struct cell<T> {}
    internal partial struct holder<T> {}
    internal partial struct number {}
    internal partial struct size {}
    [GoValueClone("v")] internal partial struct slot<T> {}
    internal partial struct stack<T> {}
    internal partial struct table<K, V> {}
    internal partial struct word {}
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
    internal interface countedΔshape<ΔT> { static abstract nint T(ΔT self); }
    internal interface setGetterΔshape<TΔself, ΔT> { static abstract void T(TΔself self, ΔT p0); static abstract ΔT W(TΔself self); }
    internal interface setterΔshape<TΔself, ΔT> { static abstract void T(TΔself self, ΔT p0); }
    internal readonly partial struct countedΔshapeOf<ΔT> : countedΔshape<ΔT> where ΔT : counted { public static nint T(ΔT self) => self.T(); }
    internal readonly partial struct setGetterΔshapeOf<TΔself, ΔT> : setGetterΔshape<TΔself, ΔT> where TΔself : setGetter<ΔT> { public static void T(TΔself self, ΔT p0) => self.T(p0); public static ΔT W(TΔself self) => self.W(); }
    internal readonly partial struct setterΔshapeOf<TΔself, ΔT> : setterΔshape<TΔself, ΔT> where TΔself : setter<ΔT> { public static void T(TΔself self, ΔT p0) => self.T(p0); }
    internal readonly partial struct setterΔshapeViasetGetter<TΔself, ΔT, W> : setterΔshape<TΔself, ΔT> where W : struct, setGetterΔshape<TΔself, ΔT> { public static void T(TΔself self, ΔT p0) => W.T(self, p0); }
    internal readonly partial struct stackжcountedΔshape<ΔT> : countedΔshape<ж<stack<ΔT>>> { public static nint T(ж<stack<ΔT>> self) => self.T(); }
    internal readonly partial struct wordжsetGetterΔshape : setGetterΔshape<ж<word>, word> { public static void T(ж<word> self, word p0) => self.T(p0); public static word W(ж<word> self) => self.W(); }
    // </ShapeWitnesses>
}
