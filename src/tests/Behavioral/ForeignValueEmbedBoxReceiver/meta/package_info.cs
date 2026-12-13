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
using static go.ForeignValueEmbedBoxReceiver.meta_package;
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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<E, Mer>(Pointer = true)]
[assembly: GoImplement<Label, Describer>(Pointer = true)]
[assembly: GoImplement<Label, Describer>]
[assembly: GoImplement<TypeMeta, KindedObject>(Pointer = true)]
[assembly: GoImplement<TypeMeta, ObjectKind>(Pointer = true)]
[assembly: GoImplement<TypeMeta, go.ForeignValueEmbedBoxReceiver.meta_package.Object>(Pointer = true)]
[assembly: GoImplement<X, Mer>(Pointer = true)]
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
[assembly: GoPositionMap("meta.go", "meta.cs", "ABkqlNgACxKggOiggA==")]
// </GoSourcePositionMaps>

namespace go.ForeignValueEmbedBoxReceiver;

using static go.ForeignValueEmbedBoxReceiver.meta_package;

[GoPackage("meta")]
public static partial class meta_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Describer {}
    public partial interface KindedObject {}
    public partial interface Mer {}
    public partial interface Object {}
    public partial interface ObjectKind {}
    public partial struct E {}
    public partial struct Label {}
    public partial struct TypeMeta {}
    public partial struct X {}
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
[GoMethodHost(typeof(meta_package.E)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class metaᴛE;
[GoMethodHost(typeof(meta_package.Label)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class metaᴛLabel;
[GoMethodHost(typeof(meta_package.TypeMeta)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class metaᴛTypeMeta;
[GoMethodHost(typeof(meta_package.X)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class metaᴛX;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class metaᴛE {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this ж<E> Ꮡe) => meta_package.M⁔(Ꮡe);
}
partial class metaᴛLabel {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Describe(this Label l) => meta_package.Describe⁔(l);
}
partial class metaᴛTypeMeta {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ObjectKind GetObjectKind(this ж<TypeMeta> Ꮡo) => meta_package.GetObjectKind⁔(Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Kind(this ref TypeMeta o) => meta_package.Kind⁔(ref o);
}
partial class metaᴛX {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this ж<X> Ꮡx) => meta_package.M⁔(Ꮡx);
}
// </MethodForwarders>
