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
using static go.ShapeWitnessForeignElement.shape_package;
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
[assembly: GoInlineConstraintLift("IdentInline", 1, "IdentInline_P")]
[assembly: GoInlineConstraintLift("Slot", 1, "IdentInline_P")]
[assembly: GoInlineConstraintLift("Slots", 1, "Slots_P")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Own, Named>(Pointer = true)]
[assembly: GoImplement<Own, Namer>(Pointer = true)]
[assembly: GoImplement<OwnVal, Named>(Pointer = true)]
[assembly: GoImplement<OwnVal, Named>]
[assembly: GoImplement<OwnVal, Namer>(Pointer = true)]
[assembly: GoImplement<OwnVal, Namer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Slot<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("shape.go", "shape.cs", "AA8gkJSQlpCUkPbYAAgS0OqUoIDMlJYACw6QAAUUlNwAChSU")]
// </GoSourcePositionMaps>

namespace go.ShapeWitnessForeignElement;

using static go.ShapeWitnessForeignElement.shape_package;

[GoPackage("shape")]
public static partial class shape_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Getter<U> {}
    public partial interface IdentInline_P<S> {}
    public partial interface Named {}
    public partial interface Namer {}
    public partial interface PtrTo<S> {}
    public partial interface Slots_P<S> {}
    [GoTypeArgs("T")] [GoValueClone("V")] public partial struct Box<T, TΔNamed> {}
    [GoTypeArgs("T", "U")] [GoValueClone("V")] public partial struct Holder<T, U, TΔGetter> {}
    public partial struct Own {}
    public partial struct OwnVal {}
    [GoBoxViews] [GoValueClone("V")] public partial struct Slot<S, P> {}
    public partial struct Slots<S, P> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface GetterΔshape<T, U> { static abstract U Get(T self); }
    public interface IdentInline_PΔshape<T, S> { static abstract @string Name(T self); }
    public interface NamedΔshape<T> { static abstract @string Name(T self); static abstract Named Rename(T self, @string s); }
    public interface PtrToΔshape<T, S> { static abstract @string Name(T self); }
    public readonly partial struct GetterΔshapeDyn<T, U> : GetterΔshape<T, U> { static global::System.Func<T, U> ᴛGet; public static U Get(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGet, typeof(T), "Get")(self); }
    public readonly partial struct GetterΔshapeOf<T, U> : GetterΔshape<T, U> where T : Getter<U> { public static U Get(T self) => self.Get(); }
    public readonly partial struct IdentInline_PΔshapeDyn<T, S> : IdentInline_PΔshape<T, S> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct IdentInline_PΔshapeOf<T, S> : IdentInline_PΔshape<T, S> where T : IdentInline_P<S> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct NamedΔshapeDyn<T> : NamedΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); static global::System.Func<T, @string, Named> ᴛRename; public static Named Rename(T self, @string s) => global::go.golib.GoShapeWitness.Bind(ref ᴛRename, typeof(T), "Rename")(self, s); }
    public readonly partial struct NamedΔshapeOf<T> : NamedΔshape<T> where T : Named { public static @string Name(T self) => self.Name(); public static Named Rename(T self, @string s) => self.Rename(s); }
    public readonly partial struct PtrToΔshapeDyn<T, S> : PtrToΔshape<T, S> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct PtrToΔshapeOf<T, S> : PtrToΔshape<T, S> where T : PtrTo<S> { public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(shape_package.Box<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class shapeᴛBox;
[GoMethodHost(typeof(shape_package.Holder<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class shapeᴛHolder;
[GoMethodHost(typeof(shape_package.Own)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class shapeᴛOwn;
[GoMethodHost(typeof(shape_package.OwnVal)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class shapeᴛOwnVal;
[GoMethodHost(typeof(shape_package.Slot<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class shapeᴛSlot;
[GoMethodHost(typeof(shape_package.Slots<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class shapeᴛSlots;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class shapeᴛBox {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Label<T, TΔNamed>(this Box<T, TΔNamed> b) where TΔNamed : struct, NamedΔshape<T> => shape_package.Label⁔<T, TΔNamed>(b);
}
partial class shapeᴛHolder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static U Got<T, U, TΔGetter>(this Holder<T, U, TΔGetter> h) where TΔGetter : struct, GetterΔshape<T, U> => shape_package.Got⁔<T, U, TΔGetter>(h);
}
partial class shapeᴛOwn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Own o) => shape_package.Name⁔(ref o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Named Rename(this ж<Own> Ꮡo, @string s) => shape_package.Rename⁔(Ꮡo, s);
}
partial class shapeᴛOwnVal {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this OwnVal v) => shape_package.Name⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Named Rename(this OwnVal v, @string s) => shape_package.Rename⁔(v, s);
}
partial class shapeᴛSlot {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Size<S, P>(this Slot<S, P> s) => shape_package.Size⁔<S, P>(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static P Ptr<S, P>(this ж<Slot<S, P>> Ꮡs) => shape_package.Ptr⁔<S, P>(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Namer Via<S, P>(this ж<Slot<S, P>> Ꮡs) => shape_package.Via⁔<S, P>(Ꮡs);
}
partial class shapeᴛSlots {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len<S, P>(this Slots<S, P> v) => shape_package.Len⁔<S, P>(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static P At<S, P>(this Slots<S, P> v, nint i) => shape_package.At⁔<S, P>(v, i);
}
// </MethodForwarders>
