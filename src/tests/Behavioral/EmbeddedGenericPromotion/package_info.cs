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
[assembly: GoDynamicTypeLift("696e746572666163657b4465636f6465282920737472696e677d", "calls_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b456e636f6465282920737472696e677d", "calls_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b5472794c6f636b282920626f6f6c3b20556e6c6f636b28297d", "held_m")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(kinds<,>), typeof(KindLister))]
[assembly: GoImplement<byPointer<nint>, sync_package.Locker>(Pointer = true)]
[assembly: GoImplement<byPointer<nint>, sync_package.Locker>]
[assembly: GoImplement<cache<@string, nint>, held_m>(Pointer = true)]
[assembly: GoImplement<cache<@string, nint>, sync_package.Locker>(Pointer = true)]
[assembly: GoImplement<go.EmbeddedGenericPromotion.lib_package.Guard, held_m>(Pointer = true)]
[assembly: GoImplement<indexes, hitter>(Pointer = true)]
[assembly: GoImplement<indexes, hitter>]
[assembly: GoImplement<intLister, Adder>(Pointer = true)]
[assembly: GoImplement<intLister, Getter>]
[assembly: GoImplement<intLister, IntLister>(Pointer = true)]
[assembly: GoImplement<intLister, IntLister>]
[assembly: GoImplement<keyed<@string, nint>, lister<nint>>]
[assembly: GoImplement<layered<nint, @string>, held_m>(Pointer = true)]
[assembly: GoImplement<layered<nint, @string>, sync_package.Locker>(Pointer = true)]
[assembly: GoImplement<localLister, Firster>]
[assembly: GoImplement<nested<@string, nint>, adder<@string>>(Pointer = true)]
[assembly: GoImplement<nested<@string, nint>, lister<@string>>(Pointer = true)]
[assembly: GoImplement<podFirster, PodFirster>]
[assembly: GoImplement<podKinds, KindLister>]
[assembly: GoImplement<podLister, PodLister>]
[assembly: GoImplement<ptrIndexer, Adder>]
[assembly: GoImplement<ptrIndexer, Getter>]
[assembly: GoImplement<ptrIndexer, IntLister>]
[assembly: GoImplement<shadowLister, Getter>]
[assembly: GoImplement<shadowLister, IntLister>]
[assembly: GoImplement<stamp<nint>, fmt_package.Stringer>]
[assembly: GoImplement<sync_package.RWMutex, held_m>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Pod))]
[assembly: GoFieldAccess(typeof(cache<,>))]
[assembly: GoFieldAccess(typeof(hits))]
[assembly: GoFieldAccess(typeof(intLister))]
[assembly: GoFieldAccess(typeof(nearer))]
[assembly: GoFieldAccess(typeof(sync_package.Cond))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("generic_struct.go", "generic_struct.cs", "AEyIAaKClKaygoKmgoKCgpSCgoL2iIKUgtaCgoKCgoKCgoKClIKCgoKUgoKCgoKClIKCgoKCkoKCgoKUgpSCgoKCgoKCgpSCgpSClIKCgv6C")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwW2gA7WgAJEIKCgoKCtIKClIKCloKClIKUgpSCmIKCgoKSloKCgoKCgpKWgoKCgoKWgoKCgoKUgg==")]
[assembly: GoPositionMap("repeated_embed.go", "repeated_embed.cs", "AFykAYKCgpSkpKaCooKUsoKygqKCsoKygg==")]
// </GoSourcePositionMaps>

namespace go;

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
    internal partial interface adder<T> {}
    internal partial interface calls_type {}
    internal partial interface calls_typeᴛ1 {}
    internal partial interface held_m {}
    internal partial interface hitter {}
    internal partial interface lister<T> {}
    internal partial struct @base<K, V> {}
    [GoBoxViews] internal partial struct @in {}
    [GoBoxViews] internal partial struct below {}
    [GoBoxViews] internal partial struct belowLast {}
    internal partial struct byPointer<T> {}
    [GoBoxViews] internal partial struct cache<K, V> {}
    internal partial struct deeper {}
    [GoBoxViews] internal partial struct direct {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct directGeneric<T> {}
    [GoBoxViews] internal partial struct directLast {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct directLastGeneric<T> {}
    internal partial struct genIndexer<T> {}
    internal partial struct genPtr<T> {}
    internal partial struct guarded<T> {}
    [GoBoxViews] internal partial struct hits {}
    [GoValueClone("v")] internal partial struct inG<T> {}
    internal partial struct inV {}
    [GoBoxViews] internal partial struct indexes {}
    [GoBoxViews] internal partial struct intLister {}
    [GoValueClone("key")] internal partial struct keyed<K, V> {}
    [GoTypeArgs("O")] internal partial struct kinds<O, OΔObject> {}
    internal partial struct layered<V, K> {}
    internal partial struct local<T> {}
    internal partial struct localLister {}
    [GoBoxViews] internal partial struct nearer {}
    [GoValueClone("keyed")] internal partial struct nested<K, V> {}
    [GoBoxViews] internal partial struct overInstance {}
    [GoBoxViews] [GoValueClone("inG", "v")] internal partial struct overInstanceGeneric<T> {}
    internal partial struct podFirster {}
    internal partial struct podKinds {}
    internal partial struct podLister {}
    internal partial struct ptrIndexer {}
    internal partial struct shadowLister {}
    [GoValueClone("v")] internal partial struct stamp<T> {}
    internal partial struct tied {}
    [GoValueClone("v")] internal partial struct timed<T> {}
    [GoValueClone("v")] internal partial struct value<T> {}
    internal partial struct valueLast {}
    internal partial struct Δclosed {}
    public partial interface Adder {}
    public partial interface Firster {}
    public partial interface Getter {}
    public partial interface IntLister {}
    public partial interface KindLister {}
    public partial interface PodFirster {}
    public partial interface PodLister {}
    public partial struct Pod {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸEmbeddedGenericPromotionꓸlib() => builtin.initPackage(typeof(EmbeddedGenericPromotion.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
