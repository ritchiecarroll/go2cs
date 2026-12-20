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
using static go.PointerCoreTypeDynamic.marsh_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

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
[assembly: GoInlineConstraintLift("Inspect", 1, "Inspect_P")]
[assembly: GoInlineConstraintLift("Values", 1, "Values_P")]
[assembly: GoInlineConstraintLift("objectValues", 1, "objectValues_P")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(objectValues<,>), typeof(ArrayMarshaler))]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AAwalJQADBCoAAsSgoKCgqaogqiCgoKogoKCpoKmggAJBqiCAAgMooKmkA==")]
// </GoSourcePositionMaps>

namespace go.PointerCoreTypeDynamic;

using static go.PointerCoreTypeDynamic.marsh_package;

[GoPackage("marsh")]
public static partial class marsh_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface objectValues_P<T> {}
    internal partial struct objectValues<T, P> {}
    public partial interface ArrayMarshaler {}
    public partial interface Inspect_P<T> {}
    public partial interface Marshaler {}
    public partial interface Values_P<T> {}
    public partial struct Encoder {}
    public partial struct Holder<P, T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(marsh_package.Encoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class marshᴛEncoder;
[GoMethodHost(typeof(marsh_package.Holder<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class marshᴛHolder;
[GoMethodHost(typeof(marsh_package.objectValues<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class marshᴛobjectValues;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class marshᴛEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error AppendObject(this ж<Encoder> Ꮡe, Marshaler m) => marsh_package.AppendObject⁔(Ꮡe, m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add(this ref Encoder e, @string s) => marsh_package.Add⁔(ref e, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Lines(this ref Encoder e) => marsh_package.Lines⁔(ref e);
}
partial class marshᴛHolder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Holder<P, T> Set<P, T>(this Holder<P, T> h, ж<T> Ꮡv) where P : /* *T */ ICorePointer<P, T> => marsh_package.Set⁔<P, T>(h, Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsNil<P, T>(this Holder<P, T> h) where P : /* *T */ ICorePointer<P, T> => marsh_package.IsNil⁔<P, T>(h);
}
partial class marshᴛobjectValues {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error MarshalArray<T, P>(this objectValues<T, P> os, ж<Encoder> Ꮡenc) => marsh_package.MarshalArray⁔<T, P>(os, Ꮡenc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static P First<T, P>(this objectValues<T, P> os) => marsh_package.First⁔<T, P>(os);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Marshaler Last<T, P>(this objectValues<T, P> os) => marsh_package.Last⁔<T, P>(os);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Marshaler Nil<T, P>(this objectValues<T, P> os) => marsh_package.Nil⁔<T, P>(os);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any Any<T, P>(this objectValues<T, P> os, nint i) => marsh_package.Any⁔<T, P>(os, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Marshaler FirstMarshaler<T, P>(this objectValues<T, P> os) => marsh_package.FirstMarshaler⁔<T, P>(os);
}
// </MethodForwarders>
