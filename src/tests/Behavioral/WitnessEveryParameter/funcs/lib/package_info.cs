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
using static go.WitnessEveryParameter.funcs.lib_package;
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
[assembly: GoImplement<SF, Sealed>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABEU0ICi0oKUpNDIlJQACgqQgpCCwoKUAAgO+JCSwKQ=")]
// </GoSourcePositionMaps>

namespace go.WitnessEveryParameter.funcs;

using static go.WitnessEveryParameter.funcs.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Doer {}
    public partial interface Handler<ΔT> {}
    public partial interface Sealed {}
    [GoTypeArgs("S")] [GoValueClone("ΔS")] public partial struct Keep<S, SΔSealed> {}
    [GoTypeArgs("H")] public partial struct Mux<H, HΔHandler> {}
    [GoTypeArgs("D")] [GoValueClone("d")] public partial struct Pool<D, DΔDoer> {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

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
    public interface DoerΔshape<T> { static abstract nint Do(T self); }
    public interface HandlerΔshape<T> { static abstract @string Name(T self); }
    public interface SealedΔshape<T> { static abstract nint @do(T self); }
    public readonly partial struct DoerΔshapeDyn<T> : DoerΔshape<T> { static global::System.Func<T, nint> ᴛDo; public static nint Do(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛDo, typeof(T), "Do")(self); }
    public readonly partial struct DoerΔshapeOf<T> : DoerΔshape<T> where T : Doer { public static nint Do(T self) => self.Do(); }
    public readonly partial struct HandlerΔshapeDyn<T> : HandlerΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct HandlerΔshapeOf<T> : HandlerΔshape<T> where T : Handler { public static @string Name(T self) => self.Name(); }
    public readonly partial struct SealedΔshapeDyn<T> : SealedΔshape<T> { public static nint @do(T self) => global::go.golib.GoShapeWitness.As<T, Sealed>(self).@do(); }
    public readonly partial struct SealedΔshapeOf<T> : SealedΔshape<T> where T : Sealed { public static nint @do(T self) => self.@do(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Keep<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛKeep;
[GoMethodHost(typeof(lib_package.Mux<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMux;
[GoMethodHost(typeof(lib_package.Pool<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPool;
[GoMethodHost(typeof(lib_package.SF)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSF;
[GoMethodHost(typeof(lib_package.Up)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛUp;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛKeep {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Run<S, SΔSealed>(this Keep<S, SΔSealed> k) where SΔSealed : struct, SealedΔshape<S> => lib_package.Run⁔<S, SΔSealed>(k);
}
partial class libᴛMux {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Mux<H, HΔHandler>> Add<H, HΔHandler>(this ж<Mux<H, HΔHandler>> Ꮡm, H h) where H : /* interface{~func(string) string} */ global::System.Delegate where HΔHandler : struct, HandlerΔshape<H> => lib_package.Add⁔<H, HΔHandler>(Ꮡm, h);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string /*out*/ Run<H, HΔHandler>(this ref Mux<H, HΔHandler> m, @string s) where H : /* interface{~func(string) string} */ global::System.Delegate where HΔHandler : struct, HandlerΔshape<H> => lib_package.Run⁔<H, HΔHandler>(ref m, s);
}
partial class libᴛPool {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Go<D, DΔDoer>(this Pool<D, DΔDoer> p) where DΔDoer : struct, DoerΔshape<D> => lib_package.Go⁔<D, DΔDoer>(p);
}
partial class libᴛSF {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint @do(this SF f) => lib_package.do⁔(f);
}
partial class libᴛUp {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Up _) => lib_package.Name⁔(_);
}
// </MethodForwarders>
