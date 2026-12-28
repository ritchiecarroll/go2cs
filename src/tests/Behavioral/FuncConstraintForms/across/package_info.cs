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
global using libꓸRow = go.FuncConstraintForms.across.lib_package.Rowᴛ1;
using lib = go.FuncConstraintForms.across.lib_package;
// </ImportedTypeAliases>

using go;
using static go.FuncConstraintForms.across_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b7e66756e6328696e742920696e743b2046756e63436f6e73747261696e74466f726d732f6163726f73732e636f6d70617261626c65327d", "local_F")]
[assembly: GoInlineConstraintLift("local", 0, "local_F")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<M, comparable2>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(conf))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("across.go", "across.cs", "AAsauJKgABASsJLwgKLCgoKUlLDqAAoOuPwAChCCgsKCgqaggKLCgoKCgoKCgpSCgpSUwoKCgIKCgIKClMaUwoKCgICAgICCkpCCqIKCgoKCgoKAkJKCgoKCggAAFoKCgoKCgoKCgoKg", "108-110:1;116-116:1;117-117:2;122-122:3;122-122:4;123-123:5;124-124:6;128-133:7;133-138:8;138-138:9;139-139:10;140-140:11;141-141:12;142-142:13;149-149:14", "", "211=Each/2/3/5,Each/3/3/10", "120:17")]
// </GoSourcePositionMaps>

namespace go.FuncConstraintForms;

using static go.FuncConstraintForms.across_package;
using lib = go.FuncConstraintForms.across.lib_package;

[GoPackage("across")]
public static partial class across_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface both<ΔT> {}
    internal partial interface comparable2 {}
    internal partial interface local_F<ΔT> {}
    public partial interface Handler<ΔT> {}
    [GoTypeArgs("K", "H")] public partial struct Mux<K, H, HΔHandler, HΔlibꓸHandler> {}
    public partial struct conf {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸFuncConstraintFormsꓸacrossꓸlib() => builtin.initPackage(typeof(go.FuncConstraintForms.across.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface bothΔshape<T> { static abstract @string Name(T self); static abstract void Reset2(T self); }
    internal interface comparable2Δshape<T> { static abstract @string Mark(T self); }
    internal interface local_FΔshape<T> : comparable2Δshape<T> {  }
    internal readonly partial struct B2ᴠbothΔshape : bothΔshape<B2> { public static @string Name(B2 self) => self.Name(); public static void Reset2(B2 self) => self.Reset2(); }
    internal readonly partial struct Mᴠlocal_FΔshape : local_FΔshape<M> { public static @string Mark(M self) => self.Mark(); }
    internal readonly partial struct bothΔshapeOf<T> : bothΔshape<T> where T : both { public static @string Name(T self) => self.Name(); public static void Reset2(T self) => self.Reset2(); }
    internal readonly partial struct comparable2ΔshapeOf<T> : comparable2Δshape<T> where T : comparable2 { public static @string Mark(T self) => self.Mark(); }
    internal readonly partial struct local_FΔshapeOf<T> : local_FΔshape<T> where T : local_F { public static @string Mark(T self) => self.Mark(); }
    public interface HandlerΔshape<T> { static abstract @string Name(T self); }
    public readonly partial struct B2ᴠlibꓸHandlerΔshape : go.FuncConstraintForms.across.lib_package.HandlerΔshape<B2> { public static @string Name(B2 self) => self.Name(); }
    public readonly partial struct GᴠlibꓸHandlerΔshape : go.FuncConstraintForms.across.lib_package.HandlerΔshape<G> { public static @string Name(G self) => self.Name(); }
    public readonly partial struct HandlerΔshapeDyn<T> : HandlerΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct HandlerΔshapeOf<T> : HandlerΔshape<T> where T : Handler { public static @string Name(T self) => self.Name(); }
    public readonly partial struct HᴠHandlerΔshape : HandlerΔshape<H> { public static @string Name(H self) => self.Name(); }
    public readonly partial struct HᴠlibꓸHandlerΔshape : go.FuncConstraintForms.across.lib_package.HandlerΔshape<H> { public static @string Name(H self) => self.Name(); }
    public readonly partial struct WithᴠlibꓸOptΔshape<T> : go.FuncConstraintForms.across.lib_package.OptΔshape<With, T> { public static @string String(With self) => self.String(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(across_package.B2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class acrossᴛB2;
[GoMethodHost(typeof(across_package.G)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class acrossᴛG;
[GoMethodHost(typeof(across_package.H)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class acrossᴛH;
[GoMethodHost(typeof(across_package.M)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class acrossᴛM;
[GoMethodHost(typeof(across_package.Mux<,,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class acrossᴛMux;
[GoMethodHost(typeof(across_package.With)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class acrossᴛWith;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class acrossᴛB2 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this B2 _) => across_package.Name⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Reset2(this B2 _) => across_package.Reset2⁔(_);
}
partial class acrossᴛG {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this G _) => across_package.Name⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Reset(this ж<G> Ꮡg) => across_package.Reset⁔(Ꮡg);
}
partial class acrossᴛH {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this H h) => across_package.Name⁔(h);
}
partial class acrossᴛM {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Mark(this M _) => across_package.Mark⁔(_);
}
partial class acrossᴛMux {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Mux<K, H, HΔHandler, HΔlibꓸHandler>> Handle<K, H, HΔHandler, HΔlibꓸHandler>(this ж<Mux<K, H, HΔHandler, HΔlibꓸHandler>> Ꮡx, K k, H h) where H : /* interface{~func(string) error} */ global::System.Delegate where HΔHandler : struct, HandlerΔshape<H> where HΔlibꓸHandler : struct, lib.HandlerΔshape<H> => across_package.Handle⁔<K, H, HΔHandler, HΔlibꓸHandler>(Ꮡx, k, h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Do<K, H, HΔHandler, HΔlibꓸHandler>(this ref Mux<K, H, HΔHandler, HΔlibꓸHandler> x, K k, @string s) where H : /* interface{~func(string) error} */ global::System.Delegate where HΔHandler : struct, HandlerΔshape<H> where HΔlibꓸHandler : struct, lib.HandlerΔshape<H> => across_package.Do⁔<K, H, HΔHandler, HΔlibꓸHandler>(ref x, k, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<@string, error> Raw<K, H, HΔHandler, HΔlibꓸHandler>(this ref Mux<K, H, HΔHandler, HΔlibꓸHandler> x, K k) where H : /* interface{~func(string) error} */ global::System.Delegate where HΔHandler : struct, HandlerΔshape<H> where HΔlibꓸHandler : struct, lib.HandlerΔshape<H> => across_package.Raw⁔<K, H, HΔHandler, HΔlibꓸHandler>(ref x, k);
}
partial class acrossᴛWith {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this With w) => across_package.String⁔(w);
}
// </MethodForwarders>
