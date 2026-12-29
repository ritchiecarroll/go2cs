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
[assembly: GoDynamicTypeLift("696e746572666163657b4f7254797065644e696c282920737472696e677d", "pointerExtensions_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Δclosed<>), typeof(counted), ConstraintProxy = true)]
[assembly: GoImplement(typeof(Δclosed<>), typeof(Δnot<>), ConstraintProxy = true)]
[assembly: GoImplement(typeof(Δclosed<>), typeof(Δsafe), ConstraintProxy = true)]
[assembly: GoImplement<@internal, growing>(ConstraintProxy = true)]
[assembly: GoImplement<@internal, growing>(Pointer = true)]
[assembly: GoImplement<@lock, counted>(ConstraintProxy = true)]
[assembly: GoImplement<@lock, Δnot<@lock>>(ConstraintProxy = true)]
[assembly: GoImplement<@lock, Δsafe>(ConstraintProxy = true)]
[assembly: GoImplement<entry, goValuer>(ConstraintProxy = true)]
[assembly: GoImplement<entry, goValuer>(Pointer = true)]
[assembly: GoImplement<entry, goValuer>]
[assembly: GoImplement<plain, peer<plain>>(ConstraintProxy = true)]
[assembly: GoImplement<plain, valuer>(Pointer = true)]
[assembly: GoImplement<plain, valuer>]
[assembly: GoImplement<plained, valuer>]
[assembly: GoImplement<slot, peer<slot>>(ConstraintProxy = true)]
[assembly: GoImplement<slot, valuer>(Pointer = true)]
[assembly: GoImplement<slotted, valuer>(Pointer = true)]
[assembly: GoImplement<slotted, valuer>]
[assembly: GoImplement<table, goValuer>(ConstraintProxy = true)]
[assembly: GoImplement<table, goValuer>(Pointer = true)]
[assembly: GoImplement<ΔMain, counted>(ConstraintProxy = true)]
[assembly: GoImplement<ΔMain, Δnot<ΔMain>>(ConstraintProxy = true)]
[assembly: GoImplement<ΔMain, Δsafe>(ConstraintProxy = true)]
[assembly: GoImplement<Δextension, counted>(ConstraintProxy = true)]
[assembly: GoImplement<Δextension, Δnot<Δextension>>(ConstraintProxy = true)]
[assembly: GoImplement<Δextension, Δsafe>(ConstraintProxy = true)]
[assembly: GoImplement<Δrecord, counted>(ConstraintProxy = true)]
[assembly: GoImplement<Δrecord, Δsafe>(ConstraintProxy = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(holder))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ACtegoKAku6UgoKogoKogoKCgoKCqIKCgoKCgqiCgoKClMyygoKm1oKCgoKCgoKCgoKCgoKCgoKCgg==", "49-49:1;126-126:1;126-126:2", "", "", "", "46:58,47:9")]
[assembly: GoPositionMap("pointermembers.go", "pointermembers.cs", "AAoWlJSUlIKClKaCgqaUptyU7rygpKDIAA4YooKUpqKCpuqCgJKmgoKCgoKEopSClIKUgqaClIKmgpSAkpSQAAYQlJTQ6pSUlJTUgoKUkKSCgoKUgJKClJCUgoKCgoKUgpSCgsSCkoSikpSClIKmgqaUgpSQkpI=", "76-78:1;83-86:1;93-93:1;98-98:1;110-110:2;127-127:3;161-161:1;168-168:2;189-189:1;212-212:2", "", "87=Invoke/1/1/2;96=Invoke/1/1/3;97=ExchangePointerWord/1/1/1,CompareExchangePointerWord/1/1/1,OnHeaderStore/1/1/1", "", "145:60,146:9,204:53,205:9,259:62,260:9")]
[assembly: GoPositionMap("renamedtypes.go", "renamedtypes.cs", "AAYS2JSg6JSg6JTYlKAADhSAgKSigqamoAAKEJCUkJSQAAgOlO7AgKSCgoKCgoKCgoKClJKSkpKSkpSClKaCgoKCog==", "", "113=main.internal.measure", "160=equal/5/5/1")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface goValuer {}
    internal partial interface growing {}
    internal partial interface measured {}
    internal partial interface peer<T> {}
    internal partial interface pointerExtensions_type {}
    internal partial interface valuer {}
    internal partial interface Δnot<T> {}
    internal partial interface Δsafe {}
    internal partial interface Δunion {}
    internal partial struct @internal {}
    internal partial struct @lock {}
    internal partial struct @required {}
    internal partial struct @scoped {}
    internal partial struct box {}
    internal partial struct entry {}
    internal partial struct holder {}
    internal partial struct plained {}
    internal partial struct reached {}
    internal partial struct slotted {}
    internal partial struct table {}
    internal partial struct Δany {}
    internal partial struct Δbuiltin {}
    internal partial struct Δclosed<T> {}
    internal partial struct Δextension {}
    internal partial struct Δnint {}
    internal partial struct Δrecord {}
    internal partial struct Δrune {}
    internal partial struct Δsstring {}
    public partial struct ΔGoFrame {}
    public partial struct ΔMain {}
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
    internal interface valuerΔshape<T> { static abstract @string Value(T self); }
    internal interface ΔunionΔshape<T> { static abstract nint Len(T self); }
    internal readonly partial struct @lockжunionΔshape : ΔunionΔshape<ж<@lock>> { public static nint Len(ж<@lock> self) => self.Len(); }
    internal readonly partial struct plainedжvaluerΔshape : valuerΔshape<ж<plained>> { public static @string Value(ж<plained> self) => (~self).Value(); }
    internal readonly partial struct plainжvaluerΔshape : valuerΔshape<ж<plain>> { public static @string Value(ж<plain> self) => (~global::go.GoReflect.ValueMethodRecv(self, "Value")).Value(); }
    internal readonly partial struct plainᴠvaluerΔshape : valuerΔshape<plain> { public static @string Value(plain self) => self.Value(); }
    internal readonly partial struct slottedжvaluerΔshape : valuerΔshape<ж<slotted>> { public static @string Value(ж<slotted> self) => self.ΔValue(); }
    internal readonly partial struct slotжvaluerΔshape : valuerΔshape<ж<slot>> { public static @string Value(ж<slot> self) => self.ΔValue(); }
    internal readonly partial struct valuerΔshapeOf<T> : valuerΔshape<T> where T : valuer { public static @string Value(T self) => self.Value(); }
    internal readonly partial struct ΔMainжunionΔshape : ΔunionΔshape<ж<ΔMain>> { public static nint Len(ж<ΔMain> self) => self.Len(); }
    internal readonly partial struct ΔclosedжunionΔshape<T> : ΔunionΔshape<ж<Δclosed<T>>> { public static nint Len(ж<Δclosed<T>> self) => self.Len(); }
    internal readonly partial struct ΔextensionжunionΔshape : ΔunionΔshape<ж<Δextension>> { public static nint Len(ж<Δextension> self) => self.Len(); }
    internal readonly partial struct ΔrecordжunionΔshape : ΔunionΔshape<ж<Δrecord>> { public static nint Len(ж<Δrecord> self) => self.Len(); }
    internal readonly partial struct ΔunionΔshapeOf<T> : ΔunionΔshape<T> where T : Δunion { public static nint Len(T self) => self.Len(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.box)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛbox;
[GoMethodHost(typeof(main_package.@internal)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛinternal;
[GoMethodHost(typeof(main_package.table)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛtable;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛbox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint len(this ref box b) => main_package.len⁔(ref b);
}
partial class mainᴛinternal {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint measure(this main_package.@internal i, nint k) => main_package.measure⁔(i, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void grow(this ref main_package.@internal i) => main_package.grow⁔(ref i);
}
partial class mainᴛtable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string ΔGoValue(this ref table t) => main_package.ΔGoValue⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool ΔIsPinnedAt(this ref table t, uintptr address) => main_package.ΔIsPinnedAt⁔(ref t, address);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool ΔIsOrderTokenAt(this ref table t, uintptr address) => main_package.ΔIsOrderTokenAt⁔(ref t, address);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uintptr ΔReadPointerWord(this ref table t) => main_package.ΔReadPointerWord⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uintptr ΔExchangePointerWord(this ref table t, uintptr word) => main_package.ΔExchangePointerWord⁔(ref t, word);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool ΔCompareExchangePointerWord(this ref table t, uintptr old, uintptr word) => main_package.ΔCompareExchangePointerWord⁔(ref t, old, word);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string ΔOnHeaderStore(this ref table t) => main_package.ΔOnHeaderStore⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void nested(this ж<table> Ꮡt) => main_package.nested⁔(Ꮡt);
}
// </MethodForwarders>
