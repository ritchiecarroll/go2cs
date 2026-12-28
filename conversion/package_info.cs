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
using static go.github.com.ritchiecarroll.hashset_package;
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

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/ritchiecarroll/hashset@v1.0.0/hashset.go", "hashset.cs", "AAk0goKCqqKCpoKqooKCpqyClKKCuKyCqIKqgoKqgoKUgoKmqIKivIKqgqqChIKmooLOgqqGgqaCgqaigs6CgryCrIKsgoKmgoK4roKCpoKCuK6CqoKqhIKogqaCgriugqyEgqqCpoKCuKyCqoSCqIKmgoK4roKshIKogqqCpoKCuA==")]
// </GoSourcePositionMaps>

namespace go.github.com.ritchiecarroll;

using static go.github.com.ritchiecarroll.hashset_package;

[GoPackage("hashset", ImportPath = "github.com/ritchiecarroll/hashset")]
public static partial class hashset_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct HashSet<T> {}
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
[GoMethodHost(typeof(hashset_package.HashSet<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class hashsetᴛHashSet;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class hashsetᴛHashSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Add<T>(this HashSet<T> hs, T item) => hashset_package.Add⁔<T>(hs, item);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Remove<T>(this HashSet<T> hs, T item) => hashset_package.Remove⁔<T>(hs, item);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint RemoveWhere<T>(this HashSet<T> hs, Func<T, bool> predicate) => hashset_package.RemoveWhere⁔<T>(hs, predicate);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsEmpty<T>(this HashSet<T> hs) => hashset_package.IsEmpty⁔<T>(hs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Clear<T>(this HashSet<T> hs) => hashset_package.Clear⁔<T>(hs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Contains<T>(this HashSet<T> hs, T item) => hashset_package.Contains⁔<T>(hs, item);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<T> Keys<T>(this HashSet<T> hs) => hashset_package.Keys⁔<T>(hs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ExceptWith<T>(this HashSet<T> hs, slice<T> other) => hashset_package.ExceptWith⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ExceptWithSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.ExceptWithSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SymmetricExceptWith<T>(this HashSet<T> hs, slice<T> other) => hashset_package.SymmetricExceptWith⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SymmetricExceptWithSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.SymmetricExceptWithSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IntersectWith<T>(this HashSet<T> hs, slice<T> other) => hashset_package.IntersectWith⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IntersectWithSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.IntersectWithSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void UnionWith<T>(this HashSet<T> hs, slice<T> other) => hashset_package.UnionWith⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void UnionWithSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.UnionWithSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool SetEquals<T>(this HashSet<T> hs, slice<T> other) => hashset_package.SetEquals⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool SetEqualsSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.SetEqualsSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Overlaps<T>(this HashSet<T> hs, slice<T> other) => hashset_package.Overlaps⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool OverlapsSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.OverlapsSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsSubsetOf<T>(this HashSet<T> hs, slice<T> other) => hashset_package.IsSubsetOf⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsSubsetOfSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.IsSubsetOfSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsProperSubsetOf<T>(this HashSet<T> hs, slice<T> other) => hashset_package.IsProperSubsetOf⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsProperSubsetOfSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.IsProperSubsetOfSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsSupersetOf<T>(this HashSet<T> hs, slice<T> other) => hashset_package.IsSupersetOf⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsSupersetOfSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.IsSupersetOfSet⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsProperSupersetOf<T>(this HashSet<T> hs, slice<T> other) => hashset_package.IsProperSupersetOf⁔<T>(hs, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsProperSupersetOfSet<T>(this HashSet<T> hs, HashSet<T> other) => hashset_package.IsProperSupersetOfSet⁔<T>(hs, other);
}
// </MethodForwarders>
