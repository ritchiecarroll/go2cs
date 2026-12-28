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
using static go.FuncConstraintForms.methods_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b207e66756e6328696e742920696e747d", "inline_F")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "named_N")]
[assembly: GoInlineConstraintLift("inline", 0, "inline_F")]
[assembly: GoInlineConstraintLift("named", 0, "named_N")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<A, named_N>]
[assembly: GoImplement<B, named_N>]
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
[assembly: GoPositionMap("methods.go", "methods.cs", "AA8cgoKClLKCkvS4lKDCkIKQkrCAAAkIoIKglLKCgqiCgoKCgoKCgoI=", "48-48:1;49-49:2;52-52:3;55-55:4")]
// </GoSourcePositionMaps>

namespace go.FuncConstraintForms;

using static go.FuncConstraintForms.methods_package;

[GoPackage("methods")]
public static partial class methods_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface inline_F<ΔT> {}
    internal partial interface named_N {}
    public partial interface Meth<ΔT> {}
    [GoTypeArgs("F")] public partial struct Holder<F, FΔMeth> {}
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
    internal interface inline_FΔshape<T> { static abstract @string Name(T self); }
    internal interface named_NΔshape<T> { static abstract @string Name(T self); }
    internal readonly partial struct Aᴠinline_FΔshape : inline_FΔshape<A> { public static @string Name(A self) => self.Name(); }
    internal readonly partial struct inline_FΔshapeOf<T> : inline_FΔshape<T> where T : inline_F { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct inline_FΔshapeViaMeth<T, W> : inline_FΔshape<T> where W : struct, MethΔshape<T> { public static @string Name(T self) => W.Name(self); }
    internal readonly partial struct named_NΔshapeOf<T> : named_NΔshape<T> where T : named_N { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct named_NΔshapeViaMeth<T, W> : named_NΔshape<T> where W : struct, MethΔshape<T> { public static @string Name(T self) => W.Name(self); }
    public interface MethΔshape<T> { static abstract @string Name(T self); static abstract (nint, error) Twice(T self, nint n); }
    public readonly partial struct AᴠMethΔshape : MethΔshape<A> { public static @string Name(A self) => self.Name(); public static (nint, error) Twice(A self, nint n) => self.Twice(n); }
    public readonly partial struct BᴠMethΔshape : MethΔshape<B> { public static @string Name(B self) => self.Name(); public static (nint, error) Twice(B self, nint n) => self.Twice(n); }
    public readonly partial struct MethΔshapeDyn<T> : MethΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); static global::System.Func<T, nint, (nint, error)> ᴛTwice; public static (nint, error) Twice(T self, nint n) => global::go.golib.GoShapeWitness.Bind(ref ᴛTwice, typeof(T), "Twice")(self, n); }
    public readonly partial struct MethΔshapeOf<T> : MethΔshape<T> where T : Meth { public static @string Name(T self) => self.Name(); public static (nint, error) Twice(T self, nint n) => self.Twice(n); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(methods_package.A)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class methodsᴛA;
[GoMethodHost(typeof(methods_package.B)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class methodsᴛB;
[GoMethodHost(typeof(methods_package.Holder<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class methodsᴛHolder;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class methodsᴛA {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this A a) => methods_package.Name⁔(a);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (nint, error) Twice(this A a, nint n) => methods_package.Twice⁔(a, n);
}
partial class methodsᴛB {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this B b) => methods_package.Name⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) Twice(this B b, nint n) => methods_package.Twice⁔(b, n);
}
partial class methodsᴛHolder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Do<F, FΔMeth>(this Holder<F, FΔMeth> h) where F : /* interface{~func(int) int} */ global::System.Delegate where FΔMeth : struct, MethΔshape<F> => methods_package.Do⁔<F, FΔMeth>(h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set<F, FΔMeth>(this ref Holder<F, FΔMeth> h, Func<nint, nint> f) where F : /* interface{~func(int) int} */ global::System.Delegate where FΔMeth : struct, MethΔshape<F> => methods_package.Set⁔<F, FΔMeth>(ref h, f);
}
// </MethodForwarders>
