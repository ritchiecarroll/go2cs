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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Fn<>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(FnI), typeof(Option<>))]
[assembly: GoImplement(typeof(M), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(None), typeof(Option<>))]
[assembly: GoImplement(typeof(One), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(Pair<,>), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2), typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(Ptr<>), typeof(Option<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(Some<>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(Some<>), typeof(go.FixedTypeAsGenericInterface.lib_package.Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(box<>), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(box<>), typeof(Setter<>), Pointer = true)]
[assembly: GoImplement(typeof(couple<,>), typeof(Titled<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(go.FixedTypeAsGenericInterface.lib_package.Couple<,>), typeof(Titled<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(go.FixedTypeAsGenericInterface.lib_package.PCouple<,>), typeof(Titled<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(go.FixedTypeAsGenericInterface.lib_package.Some<>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(go.FixedTypeAsGenericInterface.lib_package.Some<>), typeof(go.FixedTypeAsGenericInterface.lib_package.Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(swap<,>), typeof(Key<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(three<,,>), typeof(Mid<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter3) })]
[assembly: GoImplement<R, J<RжJ>>(ConstraintProxy = true)]
[assembly: GoImplement<S, I<ж<S>>>(Pointer = true)]
[assembly: GoImplement<U, I<ж<U>>>(Pointer = true)]
[assembly: GoImplement<go.FixedTypeAsGenericInterface.lib_package.W, go.FixedTypeAsGenericInterface.lib_package.I<go.FixedTypeAsGenericInterface.lib_package.жI<go.FixedTypeAsGenericInterface.lib_package.W>>>(ConstraintProxy = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Ptr<>))]
[assembly: GoFieldAccess(typeof(box<>))]
[assembly: GoFieldAccess(typeof(couple<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("choices.go", "choices.cs", "AB84goKUgoKCgoKCgoKCgoKUgoKCgoKCgoKCgoKCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "ABUioKKCAAsSgpSCgoKCgoKCgoKC2AAQFIKCgoKUgICigoKCgoKCwqKCgoKCgoKUgpSCgoLqgpSUgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCwoKCgoKCgpKAkoKCgg==", "63-63:1;64-64:1;83-83:1;128-131:1;129-129:1.1", "", "166=Invoke/1/1/3", "", "168:46,169:13")]
[assembly: GoPositionMap("self.go", "self.cs", "AAwcAAoM+sCApIKCgoKCgoKCgoKi")]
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
    internal partial struct assign_s<T> {}
    [GoValueClone("v")] internal partial struct box<T> {}
    internal partial struct couple<A, B> {}
    internal partial struct holder<T> {}
    [GoValueClone("k", "e")] internal partial struct swap<K, E> {}
    [GoValueClone("a", "b", "c")] internal partial struct three<A, B, C> {}
    public partial interface Getter<K, V> {}
    public partial interface I<T> {}
    public partial interface J<T> {}
    public partial interface Key<K, E> {}
    public partial interface Mid<X, Y> {}
    public partial interface Option<T> {}
    public partial interface Setter<T> {}
    public partial interface Titled<T> {}
    public partial struct M {}
    public partial struct None {}
    public partial struct One {}
    [GoValueClone("a", "b")] public partial struct Pair<A, B> {}
    [GoValueClone("v")] public partial struct Ptr<T> {}
    public partial struct R {}
    public partial struct S {}
    [GoValueClone("v")] public partial struct Some<T> {}
    [GoTypeArgs("T")] [GoValueClone("last")] public partial struct Tree<T, TΔI> {}
    public partial struct U {}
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
    public interface IΔshape<TΔself, T> { static abstract bool Same(TΔself self, T p0); }
    public readonly partial struct IΔshapeOf<TΔself, T> : IΔshape<TΔself, T> where TΔself : I<T> { public static bool Same(TΔself self, T p0) => self.Same(p0); }
    public readonly partial struct UжIΔshape : IΔshape<ж<U>, ж<U>> { public static bool Same(ж<U> self, ж<U> p0) => self.Same(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.swap<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛswap;
[GoMethodHost(typeof(main_package.three<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛthree;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛswap {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static K Key<K, E>(this swap<K, E> s) => main_package.Key⁔<K, E>(s);
}
partial class mainᴛthree {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static B Mid<A, B, C>(this three<A, B, C> t) => main_package.Mid⁔<A, B, C>(t);
}
// </MethodForwarders>
