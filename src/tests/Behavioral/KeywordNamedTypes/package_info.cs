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
[assembly: GoDynamicTypeLift("696e746572666163657b68656c64282920626f6f6c7d", "keywordLocalIface_params")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(holder<,>), typeof(@operator))]
[assembly: GoImplement<@event, @operator>]
[assembly: GoImplement<@event, @sealed>]
[assembly: GoImplement<@fixed, @lock>(Pointer = true)]
[assembly: GoImplement<@fixed, @lock>]
[assembly: GoImplement<@fixed, sizer>(Pointer = true)]
[assembly: GoImplement<@fixed, sizer>]
[assembly: GoImplement<@foreach, measured>(Pointer = true)]
[assembly: GoImplement<@static, measured>(Pointer = true)]
[assembly: GoImplement<holder<@event, @operatorΔshapeOf<@event>>, @operator>]
[assembly: GoImplement<holder<ж<@params>, @paramsжoperatorΔshape>, @operator>]
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<@short, dword>(Inverted = true, ValueType = "int16")]
[assembly: GoImplicitConv<dword, @short>(Inverted = true, ValueType = "uint32")]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(@base))]
[assembly: GoFieldAccess(typeof(@do))]
[assembly: GoFieldAccess(typeof(@foreach))]
[assembly: GoFieldAccess(typeof(@in))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("composed.go", "composed.cs", "ABosgriClLKCgqaQlsAACAiQlNKAkoLMABUmgICkgoKCgpSCtoKCgoKUsoKCgoKCgpQ=", "46-46:1", "", "", "", "72:96,73:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABU4lIKmgqaCAAcwgoiCguqCgoKUgpTogoKC6oKCgu7eoAAIDKCklIKUgpSClIKUgpSClIKClIKCgpSCgpQ=")]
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
    internal partial interface @lock {}
    internal partial interface @object<T> {}
    internal partial interface @operator {}
    internal partial interface @sealed {}
    internal partial interface keywordLocalIface_params {}
    internal partial interface measured {}
    internal partial interface sizer {}
    internal partial struct @base {}
    [GoBoxViews] internal partial struct @do {}
    internal partial struct @event {}
    internal partial struct @file {}
    internal partial struct @fixed {}
    [GoBoxViews] internal partial struct @foreach {}
    [GoBoxViews] internal partial struct @in {}
    internal partial struct @params {}
    internal partial struct @short {}
    internal partial struct @static {}
    internal partial struct dword {}
    [GoTypeArgs("T")] [GoValueClone("v")] internal partial struct holder<T, TΔoperator> {}
    internal partial struct keywordLocalRef_ref {}
    internal partial struct keywordLocalStruct_params {}
    internal partial struct plainLocalStruct_sizes {}
    internal partial struct Δclosed {}
    internal partial struct Δextension {}
    internal partial struct Δunion {}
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
    internal interface @objectΔshape<TΔself, T> { static abstract void Set(TΔself self, @string s); static abstract @string Text(TΔself self); }
    internal interface @operatorΔshape<T> { static abstract @string Text(T self); }
    internal interface @sealedΔshape<T> { static abstract nint Len(T self); static abstract @string Text(T self); }
    internal readonly partial struct @objectΔshapeOf<TΔself, T> : @objectΔshape<TΔself, T> where TΔself : @object<T> { public static void Set(TΔself self, @string s) => self.Set(s); public static @string Text(TΔself self) => self.Text(); }
    internal readonly partial struct @operatorΔshapeDyn<T> : @operatorΔshape<T> { static global::System.Func<T, @string> ᴛText; public static @string Text(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛText, typeof(T), "Text")(self); }
    internal readonly partial struct @operatorΔshapeOf<T> : @operatorΔshape<T> where T : @operator { public static @string Text(T self) => self.Text(); }
    internal readonly partial struct @operatorΔshapeViasealed<T, W> : @operatorΔshape<T> where W : struct, @sealedΔshape<T> { public static @string Text(T self) => W.Text(self); }
    internal readonly partial struct @paramsжobjectΔshape : @objectΔshape<ж<@params>, @params> { public static void Set(ж<@params> self, @string s) => self.Set(s); public static @string Text(ж<@params> self) => self.Text(); }
    internal readonly partial struct @paramsжoperatorΔshape : @operatorΔshape<ж<@params>> { public static @string Text(ж<@params> self) => self.Text(); }
    internal readonly partial struct @sealedΔshapeOf<T> : @sealedΔshape<T> where T : @sealed { public static nint Len(T self) => self.Len(); public static @string Text(T self) => self.Text(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
