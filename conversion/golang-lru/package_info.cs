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
using static go.github.com.hashicorp.golang_lru.v2.lru_package;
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
[assembly: GoImplement(typeof(go.github.com.hashicorp.golang_lru.v2.simplelru_package.LRU<,>), typeof(go.github.com.hashicorp.golang_lru.v2.simplelru_package.LRUCache<,>), Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cache<,>))]
[assembly: GoFieldAccess(typeof(TwoQueueCache<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/hashicorp/golang-lru/v2@v2.0.7/2q.go", "2q.cs", "ABpcgqqCgpSClIKogpaCgpSCgpSCgqgACBKosoKWgIK6gIKCgqiYwoKYgoKqgoKCqoKCgoKogoKWhIKCgqqCgoKoqKKCgqiigpaCgoKWgoKUgqiCgpSqooKCgoKqooKCgoKosoKCgpSClIKUlqKCgoKCgpiygoKqsoKCgpQ=")]
[assembly: GoPositionMap("github.com/hashicorp/golang-lru/v2@v2.0.7/lru.go", "lru.cs", "ABU2gqq0poKCpIKmgoKqooKoooKCgoKCgpSEgoLM0oKCgoKCgpSCgpSo0oKCgqqygoKCqtKCgoKs0oKCgoKClIKCgpSCgpSs8oKCgoKCgpSCgoKUgoKUqMKCgoKCgoKUgoKUqLKCgoKCgoKUgoKCpqjSgoKCgoKClIKClKjSgoKCqKKCgoKoooKCgqiigoKC")]
// </GoSourcePositionMaps>

namespace go.github.com.hashicorp.golang_lru.v2;

using static go.github.com.hashicorp.golang_lru.v2.lru_package;

[GoPackage("lru", ImportPath = "github.com/hashicorp/golang-lru/v2")]
public static partial class lru_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoBoxViews] public partial struct Cache<K, V> {}
    [GoBoxViews] public partial struct TwoQueueCache<K, V> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸhashicorpꓸgolang_lruꓸv2ꓸsimplelru() => builtin.initPackage(typeof(go.github.com.hashicorp.golang_lru.v2.simplelru_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lru_package.Cache<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class lruᴛCache;
[GoMethodHost(typeof(lru_package.TwoQueueCache<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class lruᴛTwoQueueCache;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class lruᴛCache {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void initEvictBuffers<K, V>(this ref Cache<K, V> c) => lru_package.initEvictBuffers⁔<K, V>(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void onEvicted<K, V>(this ref Cache<K, V> c, K k, V v) => lru_package.onEvicted⁔<K, V>(ref c, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Purge<K, V>(this ж<Cache<K, V>> Ꮡc) => lru_package.Purge⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool /*evicted*/ Add<K, V>(this ж<Cache<K, V>> Ꮡc, K key, V value) => lru_package.Add⁔<K, V>(Ꮡc, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (V value, bool ok) Get<K, V>(this ж<Cache<K, V>> Ꮡc, K key) => lru_package.Get⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Contains<K, V>(this ж<Cache<K, V>> Ꮡc, K key) => lru_package.Contains⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (V value, bool ok) Peek<K, V>(this ж<Cache<K, V>> Ꮡc, K key) => lru_package.Peek⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (bool ok, bool evicted) ContainsOrAdd<K, V>(this ж<Cache<K, V>> Ꮡc, K key, V value) => lru_package.ContainsOrAdd⁔<K, V>(Ꮡc, key, value);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (V previous, bool ok, bool evicted) PeekOrAdd<K, V>(this ж<Cache<K, V>> Ꮡc, K key, V value) => lru_package.PeekOrAdd⁔<K, V>(Ꮡc, key, value);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool /*present*/ Remove<K, V>(this ж<Cache<K, V>> Ꮡc, K key) => lru_package.Remove⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint /*evicted*/ Resize<K, V>(this ж<Cache<K, V>> Ꮡc, nint size) => lru_package.Resize⁔<K, V>(Ꮡc, size);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (K key, V value, bool ok) RemoveOldest<K, V>(this ж<Cache<K, V>> Ꮡc) => lru_package.RemoveOldest⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (K key, V value, bool ok) GetOldest<K, V>(this ж<Cache<K, V>> Ꮡc) => lru_package.GetOldest⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<K> Keys<K, V>(this ж<Cache<K, V>> Ꮡc) => lru_package.Keys⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<V> Values<K, V>(this ж<Cache<K, V>> Ꮡc) => lru_package.Values⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len<K, V>(this ж<Cache<K, V>> Ꮡc) => lru_package.Len⁔<K, V>(Ꮡc);
}
partial class lruᴛTwoQueueCache {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (V value, bool ok) Get<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc, K key) => lru_package.Get⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc, K key, V value) => lru_package.Add⁔<K, V>(Ꮡc, key, value);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void ensureSpace<K, V>(this ref TwoQueueCache<K, V> c, bool recentEvict) => lru_package.ensureSpace⁔<K, V>(ref c, recentEvict);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc) => lru_package.Len⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint /*evicted*/ Resize<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc, nint size) => lru_package.Resize⁔<K, V>(Ꮡc, size);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<K> Keys<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc) => lru_package.Keys⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<V> Values<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc) => lru_package.Values⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Remove<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc, K key) => lru_package.Remove⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Purge<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc) => lru_package.Purge⁔<K, V>(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Contains<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc, K key) => lru_package.Contains⁔<K, V>(Ꮡc, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (V value, bool ok) Peek<K, V>(this ж<TwoQueueCache<K, V>> Ꮡc, K key) => lru_package.Peek⁔<K, V>(Ꮡc, key);
}
// </MethodForwarders>
