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
using @internal = go.github.com.hashicorp.golang_lru.v2.internal_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.hashicorp.golang_lru.v2.expirable_package;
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
[assembly: GoFieldAccess(typeof(LRU<,>))]
[assembly: GoFieldAccess(typeof(go.github.com.hashicorp.golang_lru.v2.internal_package.Entry<,>))]
[assembly: GoFieldAccess(typeof(time_package.Ticker))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/hashicorp/golang-lru/v2@v2.0.7/expirable/expirable_lru.go", "expirable_lru.cs", "ACNsgoKUgqYACBSCgq6CgoKSgrSk2qqigoKigpSUgoKmgprCgoKWgoKCgoKCqJKClISClKiygoKChIKUgpSasoKCgpqygoKChIKUlJqygoKCgpSoooKCgoKUmKKCgoKUmKKCgoKClKqigoKCgoKCgpSClKiigoKoooKCgoKUgoKUgpSCAAIggoK6ooKCgoK8ooKChIKCgpSClIKoooKCgoK6og==", "82-93:1", "", "44=NewList/1/1/3")]
// </GoSourcePositionMaps>

namespace go.github.com.hashicorp.golang_lru.v2;

using static go.github.com.hashicorp.golang_lru.v2.expirable_package;
using @internal = go.github.com.hashicorp.golang_lru.v2.internal_package;

[GoPackage("expirable", ImportPath = "github.com/hashicorp/golang-lru/v2/expirable")]
public static partial class expirable_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct bucket<K, V> {}
    [GoBoxViews] public partial struct LRU<K, V> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸhashicorpꓸgolang_lruꓸv2ꓸinternal() => builtin.initPackage(typeof(go.github.com.hashicorp.golang_lru.v2.internal_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(expirable_package.LRU<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class expirableᴛLRU;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class expirableᴛLRU {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Purge<K, V>(this ж<LRU<K, V>> Ꮡc) => expirable_package.Purge⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool /*evicted*/ Add<K, V>(this ж<LRU<K, V>> Ꮡc, K key, V value) => expirable_package.Add⁔<K, V>(Ꮡc, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (V value, bool ok) Get<K, V>(this ж<LRU<K, V>> Ꮡc, K key) => expirable_package.Get⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool /*ok*/ Contains<K, V>(this ж<LRU<K, V>> Ꮡc, K key) => expirable_package.Contains⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (V value, bool ok) Peek<K, V>(this ж<LRU<K, V>> Ꮡc, K key) => expirable_package.Peek⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Remove<K, V>(this ж<LRU<K, V>> Ꮡc, K key) => expirable_package.Remove⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (K key, V value, bool ok) RemoveOldest<K, V>(this ж<LRU<K, V>> Ꮡc) => expirable_package.RemoveOldest⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (K key, V value, bool ok) GetOldest<K, V>(this ж<LRU<K, V>> Ꮡc) => expirable_package.GetOldest⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<K> Keys<K, V>(this ж<LRU<K, V>> Ꮡc) => expirable_package.Keys⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<V> Values<K, V>(this ж<LRU<K, V>> Ꮡc) => expirable_package.Values⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len<K, V>(this ж<LRU<K, V>> Ꮡc) => expirable_package.Len⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint /*evicted*/ Resize<K, V>(this ж<LRU<K, V>> Ꮡc, nint size) => expirable_package.Resize⁔<K, V>(Ꮡc, size);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void removeOldest<K, V>(this ref LRU<K, V> c) => expirable_package.removeOldest⁔<K, V>(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void removeElement<K, V>(this ref LRU<K, V> c, ж<@internal.Entry<K, V>> Ꮡe) => expirable_package.removeElement⁔<K, V>(ref c, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void deleteExpired<K, V>(this ж<LRU<K, V>> Ꮡc) => expirable_package.deleteExpired⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addToBucket<K, V>(this ref LRU<K, V> c, ж<@internal.Entry<K, V>> Ꮡe) => expirable_package.addToBucket⁔<K, V>(ref c, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void removeFromBucket<K, V>(this ref LRU<K, V> c, ж<@internal.Entry<K, V>> Ꮡe) => expirable_package.removeFromBucket⁔<K, V>(ref c, Ꮡe);
}
// </MethodForwarders>
