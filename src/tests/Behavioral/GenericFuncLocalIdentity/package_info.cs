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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(implP_w<>), typeof(setter), Pointer = true)]
[assembly: GoImplement(typeof(impl_w<>), typeof(getter))]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(all_result<>))]
[assembly: GoFieldAccess(typeof(mix_key<>))]
[assembly: GoFieldAccess(typeof(rec_node<>))]
[assembly: GoFieldAccess(typeof(typeOf_b<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("kinds.go", "kinds.cs", "AA0YggA0FqIAAC6CgoKCgoKCgoKCgoKCgoKCgpQAFAyC+IKKggAIBoKYpKSkpJQADxCirIyAkoKCgpSCggAIBqKGgpSAgJKClIKC9qIACQiCiqKkgoKUqIKClIIACwKCgoKAkpKSgoI=", "57-57:1;124-124:1;142-142:1;182-182:1", "", "91=ToUpper/1/1/1", "", "173:53,174:9")]
[assembly: GoPositionMap("main.go", "main.cs", "AAkQgsiC6ILYgoQACgqCAAoIgoL2gpakpoKCgoKCsoKCgoKCgg==", "38-38:1")]
[assembly: GoPositionMap("uses.go", "uses.cs", "AB8SooSCgoqIgoKCkpKCgpCAkoKCgoKCgoKUgoKCgoKCABEMsoqigoKmlIKUgoKUpqaCggALAqI=", "26-26:1;27-27:2;30-30:3;58-65:1;59-63:1.1;83-83:1", "", "69=Invoke/3/3/1", "", "95:53,96:13")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface getter {}
    [GoLocalName("local")] internal partial interface iface_local<T> {}
    [GoLocalName("seen")] internal partial interface mix_seen<T> {}
    internal partial interface setter {}
    internal partial struct @base {}
    [GoLocalName("result")] internal partial struct all_result<T> {}
    [GoLocalName("state")] internal partial struct each_state<K, V> {}
    [GoLocalName("step")] internal partial struct each_step<K, V> {}
    [GoLocalName("mark")] internal partial struct erased_mark<T> {}
    [GoBoxViews] [GoLocalName("w")] internal partial struct implP_w<T> {}
    [GoLocalName("w")] internal partial struct impl_w<T> {}
    [GoLocalName("key")] internal partial struct isMine_key<T> {}
    [GoLocalName("key")] internal partial struct key_key<T> {}
    [GoLocalName("ar")] internal partial struct kinds_ar<T> {}
    [GoLocalName("bo")] internal partial struct kinds_bo<T> {}
    [GoLocalName("ch")] internal partial struct kinds_ch<T> {}
    [GoLocalName("chain")] internal partial struct kinds_chain<T> {}
    [GoLocalName("dt")] internal partial struct kinds_dt<T> {}
    [GoLocalName("fl")] internal partial struct kinds_fl<T> {}
    [GoLocalName("inner")] internal partial struct kinds_inner<T> {}
    [GoLocalName("mp")] internal partial struct kinds_mp<T> {}
    [GoLocalName("nst")] internal partial struct kinds_nst<T> {}
    [GoLocalName("ot")] [GoValueClone("Value")] internal partial struct kinds_ot<T> {}
    [GoLocalName("ov")] internal partial struct kinds_ov<T> {}
    [GoLocalName("pi")] internal partial struct kinds_pi<T> {}
    [GoLocalName("sl")] internal partial struct kinds_sl<T> {}
    [GoLocalName("st")] internal partial struct kinds_st<T> {}
    [GoLocalName("tm")] internal partial struct kinds_tm<T> {}
    internal partial struct list<K, V> {}
    [GoLocalName("mark")] internal partial struct mark_mark<T> {}
    internal partial struct mix_anon<T> {}
    internal partial struct mix_func_r<T> {}
    [GoLocalName("key")] internal partial struct mix_key<T> {}
    [GoLocalName("keys")] internal partial struct mix_keys<T> {}
    [GoLocalName("table")] internal partial struct mix_table<T> {}
    [GoValueClone("v")] internal partial struct nst2<T> {}
    [GoLocalName("num")] internal partial struct num_num<T> {}
    [GoLocalName("count")] internal partial struct number_count<T> {}
    [GoLocalName("failure")] internal partial struct number_failure<T> {}
    internal partial struct op<T> {}
    [GoValueClone("v")] internal partial struct over<T> {}
    [GoLocalName("node")] internal partial struct rec_node<T> {}
    [GoLocalName("tree")] internal partial struct rec_tree<T> {}
    [GoLocalName("t")] internal partial struct twice_t<T> {}
    [GoLocalName("t")] internal partial struct twice_tᴛ1<T> {}
    [GoLocalName("a")] internal partial struct typeOf_a<T> {}
    [GoLocalName("b")] internal partial struct typeOf_b<T> {}
    [GoLocalName("box")] [GoValueClone("v")] internal partial struct used_box<T> {}
    [GoValueClone("v")] public partial struct G<T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
