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
[assembly: GoImplement<Own<text>, fmt_package.Stringer>]
[assembly: GoImplement<ints, Vec<ints, nint>>]
[assembly: GoImplement<mixed, mixer>]
[assembly: GoImplement<text, fmt_package.Stringer>]
[assembly: GoImplement<世界, 話す>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(nilInt))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("caseless.go", "caseless.cs", "AAwagoKU/LgAChKUupSCgoKCgoKCgoKCguqCgoIABxSCgoKCgoKmooKCgoK4goKCpg==", "93-97:1", "", "", "", "98:42,99:9")]
[assembly: GoPositionMap("foreignkeys.go", "foreignkeys.cs", "ABMogoKCgoKCgoKCgqiCgoKClIKCgoL8ADRkgoKCgoKCgoI=")]
[assembly: GoPositionMap("guards.go", "guards.cs", "6oKUpLS4gpS0uIK0pJSmgoKCggAKDpSClKS0grSUpoKUxJSmgqSCgpSmgoI=", "84-84:1")]
[assembly: GoPositionMap("main.go", "main.cs", "AA0ggoKCgg==")]
[assembly: GoPositionMap("nils.go", "nils.cs", "AAgKgoKCpqCkooKUpoKCpoKCgpSAgqSAgICSgpSmgoKCgu6CgoKCggAPJoKCgoKCgoKChJbogqiCgoKmgpKCkpKCkpKCgoKCgg==", "33-33:1")]
[assembly: GoPositionMap("ownname.go", "ownname.cs", "ABUulLKCgoKCgoKUpqD+oKS4oLj4kLiClJCUoMiUgoLCgoKCkoKCgoKCkg==", "30-30:1;83-83:1")]
[assembly: GoPositionMap("typeparams.go", "typeparams.cs", "6rCioKKw+NKClAAHEJTugqaWlKKCgoKmoJSCkoKSgoKCgoKCgg==", "42-42:1")]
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
    internal partial interface mixer {}
    internal partial interface number<ΔT> {}
    internal partial interface stringer {}
    internal partial struct elsewhere {}
    internal partial struct elsewhereList<T> {}
    internal partial struct elsewheres {}
    internal partial struct fieldKey {}
    internal partial struct fieldRec {}
    internal partial struct fieldText {}
    [GoLocalName("localList")] internal partial struct genericKeys_localList<T> {}
    [GoValueClone("v")] internal partial struct holder<Δstring> {}
    internal partial struct ints {}
    internal partial struct keyed {}
    internal partial struct keyedList<T> {}
    internal partial struct keyedMap<K, V> {}
    [GoValueClone("nil", "b")] internal partial struct keyedPair<A, B> {}
    internal partial struct keyedPtrs<E> {}
    [GoLocalName("nil")] internal partial struct localType_nil {}
    internal partial struct mixed {}
    internal partial struct name {}
    [GoValueClone("h")] internal partial struct nilArray {}
    [GoValueClone("h")] internal partial struct nilArrayBelow {}
    internal partial struct nilBase {}
    [GoValueClone("nil")] internal partial struct nilGeneric<T> {}
    [GoValueClone("arr")] internal partial struct nilHold {}
    [GoValueClone("h")] internal partial struct nilInt {}
    [GoValueClone("Value")] internal partial struct nilNamed {}
    internal partial struct nilPromoted {}
    internal partial struct nilPtr {}
    [GoValueClone("nilHold")] internal partial struct nilText {}
    internal partial struct ownRows<T> {}
    [GoValueClone("error", "b")] internal partial struct pair<Δerror, Δnil> {}
    internal partial struct text {}
    [GoValueClone("v")] internal partial struct 箱<T> {}
    public partial interface Vec<Vecᴛ, E> {}
    public partial interface 話す {}
    [GoValueClone("v")] public partial struct Box<Boxᴛ> {}
    [GoValueClone("Head")] public partial struct Chain<Chainᴛ, Next> {}
    public partial struct Map<Mapᴛ> {}
    public partial struct Outer {}
    [GoValueClone("Inner")] public partial struct Own<Ownᴛ> {}
    public partial struct 世界 {}
    public partial struct 数 {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.ints)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛints;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛints {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Size(this ints x) => main_package.Size⁔(x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Same(this ints x, ints y) => main_package.Same⁔(x, y);
}
// </MethodForwarders>
