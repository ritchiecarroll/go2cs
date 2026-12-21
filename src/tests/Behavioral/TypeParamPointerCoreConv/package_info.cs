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
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(arrOuter))]
[assembly: GoFieldAccess(typeof(cell))]
[assembly: GoFieldAccess(typeof(deep))]
[assembly: GoFieldAccess(typeof(inner))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(pairHolder<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA0WkJaQlpCUooKokJaQ+pCUkJaQlJCUoJaQmKKCpqKCppD6ooIADRyQlJCUkJSQ+pCUkPiQmJCUkJSigoKmlKKCgoKmkJaQzMimqAAIEJD+kLqigoKUgpSCgpSCgpSmwoKClKiigoKUqKiCgoKCAAgQkJSQlqiCgpSClKbIgoKUgpSqlKDoooKCqJCUkJaQmKKCgoKC6qKCAAoOooKCpqKCgqaUooKCgoKmooKCgoKmwoKCgoKmwoKCgoKmgoKUlIKClIKCgoKkgpSClJSClIKUgoKC0oKUgoKCgrKClIKCtIKCgoKCgoKC1IKCgsSCgoKigoKUgoKCgoCAkoKCgICSgICSgoKCgoLC8sKC", "411-411:1;414-414:2;415-415:3")]
[assembly: GoPositionMap("nestedindex.go", "nestedindex.cs", "AAoUoICioICAgKKggKKggKKggKKggKiigoKCgoKCppCUooKmwoKCAAgKooKmooKCgqaigoKCpoKCgoKCgoKCgoKUgoKCgoKCgoKCgg==")]
[assembly: GoPositionMap("slicedconv.go", "slicedconv.cs", "AAYQooKCgoKCgoKCgoKCpsKCgqaigoKCgqiigoKCpqKCpqKCpqKCqsKCgoKCgoKmooKCgoKCgqbCgoKCgoKCgoKmgoKCgoKCgoKCgoKCgoKCgoKC")]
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
    internal partial struct approxCmpHolder<P> {}
    [GoBoxViews] [GoValueClone("arr")] internal partial struct arrHolder {}
    [GoBoxViews] [GoValueClone("@in")] internal partial struct arrOuter {}
    [GoBoxViews] internal partial struct cell {}
    internal partial struct cmpHolder<P> {}
    internal partial struct derefHolder<P> {}
    internal partial struct exactDerefHolder<P, T> {}
    internal partial struct exactHolder<P, T> {}
    internal partial struct holder<P> {}
    [GoBoxViews] internal partial struct inner {}
    [GoBoxViews] [GoValueClone("@in")] internal partial struct nestCell {}
    [GoBoxViews] [GoValueClone("t")] internal partial struct pairHolder<T, P> {}
    internal partial struct plainHolder {}
    internal partial struct reachHolder<P> {}
    public partial interface Cmp {}
    public partial struct ArrPtr {}
    public partial struct DeepPtr {}
    public partial struct NodePtr {}
    [GoBoxViews] public partial struct deep {}
    public partial struct node {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.approxCmpHolder<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛapproxCmpHolder;
[GoMethodHost(typeof(main_package.cmpHolder<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛcmpHolder;
[GoMethodHost(typeof(main_package.derefHolder<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛderefHolder;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛapproxCmpHolder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint read<P>(this approxCmpHolder<P> c) where P : /* interface{~*go2cs/TypeParamPointerCoreConv.node; go2cs/TypeParamPointerCoreConv.Cmp} */ ICorePointer<P, node> => main_package.read⁔<P>(c);
}
partial class mainᴛcmpHolder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint read<P>(this cmpHolder<P> c) where P : /* interface{*go2cs/TypeParamPointerCoreConv.node; go2cs/TypeParamPointerCoreConv.Cmp} */ ICorePointer<P, node> => main_package.read⁔<P>(c);
}
partial class mainᴛderefHolder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint read<P>(this derefHolder<P> h) where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep> => main_package.read⁔<P>(h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void write<P>(this derefHolder<P> h, deep d) where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep> => main_package.write⁔<P>(h, d);
}
// </MethodForwarders>
