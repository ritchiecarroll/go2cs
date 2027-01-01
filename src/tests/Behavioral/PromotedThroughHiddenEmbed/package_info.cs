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
[assembly: GoTypeAlias("Link", "go.PromotedThroughHiddenEmbed.codec_package.Conn")]
[assembly: GoTypeAlias("Mutex", "go.sync_package.Mutex")]
[assembly: GoTypeAlias("Own", "go.main_package.own")]
[assembly: GoTypeAlias("Second", "go.PromotedThroughHiddenEmbed.codec_package.Conn")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<go.PromotedThroughHiddenEmbed.codec_package.Decoder, decoder>(Pointer = true)]
[assembly: GoImplement<go.PromotedThroughHiddenEmbed.codec_package.Decoder, decoder>]
[assembly: GoImplement<go.PromotedThroughHiddenEmbed.codec_package.Handle, decoder>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Book))]
[assembly: GoFieldAccess(typeof(Holder))]
[assembly: GoFieldAccess(typeof(Server))]
[assembly: GoFieldAccess(typeof(linked))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("aliased.cs", 124, 5, 2)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("aliased.go", "aliased.cs", "ABgugICApAAGFKKCgoKmgoKCpoKCgoCSgoKCgoKClKKCgoKCgoKgkoKCgpKSgoKCgpSCgoKUgoKCgoKCgoKogoKCgpCSgpKCgoKCgoKCgoKCgoKClIKCgoKCgg==", "51-51:1;67-67:1;79-81:2;100-100:1;109-112:2", "", "94=Invoke/1/1/2;127=Invoke/1/1/3", "61:17,63:17,87:31,104:15", "56:51,57:9,78:57,79:9,115:46,116:9")]
[assembly: GoPositionMap("deferred.go", "deferred.cs", "AB4+goKCgoKCgoKClIKCgoKCgoKUsoKCgoKClKKCgoKUgoKCgpKSgpaCgoKCkpKCgoKClIKCgoKCgpSCgoKClIKCgoKCgoKmgoKCgoKCgoKCkoKSgqaCgoKCsoKCgoKCkoLmgoiCgpKCAAoUooKCgpKSkpKSkpKSkpKCgoKSgpKC0oKCgpSCgoKCgoKCgoKCgoKCgg==", "103-107:1;172-176:1", "182=PromotedThroughHiddenEmbed/codec.Stamp.Next;182=PromotedThroughHiddenEmbed/codec.Stamp.Show", "111=Invoke/1/1/4;198=Invoke/1/1/4", "35:17,37:17,38:17,47:17,58:17,77:17,88:17,90:17,99:17,113:21,126:15,132:25,165:17,185:17,187:17,189:27,191:23,193:17,195:23,197:23,201:21,203:21,208:21,211:21")]
[assembly: GoPositionMap("expressions.go", "expressions.cs", "ACs2lJSCgoKCgoKCgoKCgoKUsoKSgoKCgpSCgoKCgJKC", "54-57:1;58-58:2", "", "75=Invoke/1/1/3", "", "79:47,80:9")]
[assembly: GoPositionMap("main.go", "main.cs", "AAgcgoKUqIKogoKCgoKCqIKCgoKClLaYgoKCkoCCpIKCgIKkgoKAgqQACAyCgoKCkoKCpoKCgoKCgoKCkpKSgoI=")]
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
    internal partial interface decoder {}
    internal partial struct clock {}
    [GoBoxViews] internal partial struct desk {}
    internal partial struct guarded {}
    [GoBoxViews] internal partial struct linked {}
    internal partial struct local {}
    [GoBoxViews] internal partial struct panel {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct rack<T> {}
    [GoBoxViews] internal partial struct unnamed_p {}
    [GoValueClone("R")] public partial struct Book {}
    [GoValueClone("id")] public partial struct Entry {}
    [GoBoxViews] public partial struct Holder {}
    [GoValueClone("key", "Pool")] public partial struct Keyed<K> {}
    [GoValueClone("id")] public partial struct Record {}
    [GoBoxViews] public partial struct Server {}
    public partial struct own {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸPromotedThroughHiddenEmbedꓸcodec() => builtin.initPackage(typeof(PromotedThroughHiddenEmbed.codec_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
