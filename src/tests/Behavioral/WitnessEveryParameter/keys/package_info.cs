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
using static go.WitnessEveryParameter.keys_package;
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
[assembly: GoImplement<D2, decKey<E2>>]
[assembly: GoImplement<E2, encKey>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(D1))]
[assembly: GoFieldAccess(typeof(E1))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("keys.go", "keys.cs", "ABougoKCggAICoKCgoKUsoKClIKCgoKCxtKCgqaCgpaCgoKCgoKCgg==", "64-64:1;64-64:2;64-64:3;67-67:4;69-69:5")]
// </GoSourcePositionMaps>

namespace go.WitnessEveryParameter;

using static go.WitnessEveryParameter.keys_package;

[GoPackage("keys")]
public static partial class keys_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface decKey<E> {}
    internal partial interface encKey {}
    public partial struct D1 {}
    public partial struct D2 {}
    public partial struct E1 {}
    public partial struct E2 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface decKeyΔshape<T, E> { static abstract slice<byte> Bytes(T self); static abstract (slice<byte>, error) Decapsulate(T self, slice<byte> p0); static abstract E EncapsulationKey(T self); }
    internal interface encKeyΔshape<T> { static abstract slice<byte> Bytes(T self); static abstract (slice<byte>, slice<byte>) Encapsulate(T self); }
    internal readonly partial struct D1жdecKeyΔshape : decKeyΔshape<ж<D1>, ж<E1>> { public static slice<byte> Bytes(ж<D1> self) => self.Bytes(); public static (slice<byte>, error) Decapsulate(ж<D1> self, slice<byte> p0) => self.Decapsulate(p0); public static ж<E1> EncapsulationKey(ж<D1> self) => self.EncapsulationKey(); }
    internal readonly partial struct E1жencKeyΔshape : encKeyΔshape<ж<E1>> { public static slice<byte> Bytes(ж<E1> self) => self.Bytes(); public static (slice<byte>, slice<byte>) Encapsulate(ж<E1> self) => self.Encapsulate(); }
    internal readonly partial struct decKeyΔshapeOf<T, E> : decKeyΔshape<T, E> where T : decKey<E> { public static slice<byte> Bytes(T self) => self.Bytes(); public static (slice<byte>, error) Decapsulate(T self, slice<byte> p0) => self.Decapsulate(p0); public static E EncapsulationKey(T self) => self.EncapsulationKey(); }
    internal readonly partial struct encKeyΔshapeOf<T> : encKeyΔshape<T> where T : encKey { public static slice<byte> Bytes(T self) => self.Bytes(); public static (slice<byte>, slice<byte>) Encapsulate(T self) => self.Encapsulate(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(keys_package.D1)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class keysᴛD1;
[GoMethodHost(typeof(keys_package.D2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class keysᴛD2;
[GoMethodHost(typeof(keys_package.E1)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class keysᴛE1;
[GoMethodHost(typeof(keys_package.E2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class keysᴛE2;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class keysᴛD1 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref D1 d) => keys_package.Bytes⁔(ref d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Decapsulate(this ref D1 d, slice<byte> b) => keys_package.Decapsulate⁔(ref d, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<E1> EncapsulationKey(this ref D1 d) => keys_package.EncapsulationKey⁔(ref d);
}
partial class keysᴛD2 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this D2 d) => keys_package.Bytes⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Decapsulate(this D2 d, slice<byte> b) => keys_package.Decapsulate⁔(d, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static E2 EncapsulationKey(this D2 d) => keys_package.EncapsulationKey⁔(d);
}
partial class keysᴛE1 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref E1 e) => keys_package.Bytes⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> shared, slice<byte> ct) Encapsulate(this ref E1 e) => keys_package.Encapsulate⁔(ref e);
}
partial class keysᴛE2 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this E2 e) => keys_package.Bytes⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> shared, slice<byte> ct) Encapsulate(this E2 e) => keys_package.Encapsulate⁔(e);
}
// </MethodForwarders>
