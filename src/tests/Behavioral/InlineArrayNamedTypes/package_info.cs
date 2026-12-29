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
[assembly: GoDynamicTypeLift("696e746572666163657b42756d702829202a496e6c696e6541727261794e616d656454797065732e6d61637d", "frames_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "frames_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<addr, Stringer>]
[assembly: GoImplement<addr, fmt_package.Stringer>(Pointer = true)]
[assembly: GoImplement<addr, fmt_package.Stringer>]
[assembly: GoImplement<addr, go.fmt_package.Stringer>(ConstraintProxy = true)]
[assembly: GoImplement<grid, Stringer>]
[assembly: GoImplement<mac, Stringer>]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(7, "bf51752a2758480d")]
[assembly: go.golib.GoInlineArrayType("frame")]
[assembly: go.golib.GoInlineArrayType("grids")]
[assembly: go.golib.GoInlineArrayType("header")]
[assembly: go.golib.GoInlineArrayType("inner")]
[assembly: go.golib.GoInlineArrayType("macs")]
[assembly: go.golib.GoInlineArrayType("pairOf")]
[assembly: go.golib.GoInlineArrayType("rec")]
[assembly: go.golib.GoInlineArrays("wide")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(frame))]
[assembly: GoFieldAccess(typeof(go.InlineArrayNamedTypes.wire_package.Header))]
[assembly: GoFieldAccess(typeof(grids))]
[assembly: GoFieldAccess(typeof(header))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(inner))]
[assembly: GoFieldAccess(typeof(locals_loc))]
[assembly: GoFieldAccess(typeof(macs))]
[assembly: GoFieldAccess(typeof(pairOf))]
[assembly: GoFieldAccess(typeof(rec))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("frames.cs", 161, 9, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("frames.go", "frames.cs", "AA0WoKKggMiygpSUooIAFSiSoICioICkAA4EgoKClIKCooKCgpKCgoKigoKCgoKCAAgCgoKCgrKClIKCkoKCgoKCgoKCgoKCgoKCkoKCgpSClJSCgpKCgsKClIKCgoKCgoKYgpKClII=", "98-107:1;111-117:2", "", "174=Invoke/1/1/6;193=ret/1/1/3")]
[assembly: GoPositionMap("locals.go", "locals.cs", "AAwWgpKgoqKClAAPGKSCgoKCgqSggICigICAooCAoqCAooCAoqKCgJKChIKCgJKCgoKCkoKCgoKCgICklIKCgoKCgIKCpICkgrT2goKCgoKCgoKCgoKCgoKigoKCgoKCgoKKgoKC", "46-46:1;52-52:1;63-63:2", "57=main.num.Get", "", "", "90:41,91:9,111:47,112:13")]
[assembly: GoPositionMap("main.go", "main.cs", "ABEeoKKgoqCioICigqKClILKoKIAFR6SoKKygpSkoICikJSCgoKUgsKCgoKCgoKCgoKCgoKCgoKClLS0goKCooKCgoKCgoKCgoKCgoKmgoKCgoKUgoKCgoIACQKCgoKCgpCSkoKClIKCgoKC", "124-124:1", "89=main.addr.String", "", "", "200:43,201:9")]
[assembly: GoPositionMap("nested.go", "nested.cs", "AA8cgoKClIKCgoKilIKCgoKCgsqg")]
[assembly: GoPositionMap("wires.go", "wires.cs", "ABAioKSCgoKUgsKCgoKCgoKCgoKCgoKCgrKCgoLyopSCgg==")]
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
    internal partial interface frames_type {}
    internal partial interface frames_typeᴛ1 {}
    [GoBoxViews] internal partial struct frame {}
    [GoValueClone("m")] internal partial struct frames_tt {}
    internal partial struct grids {}
    [GoBoxViews] internal partial struct header {}
    [GoBoxViews] internal partial struct holder {}
    [GoBoxViews] [GoLocalName("loc")] internal partial struct locals_loc {}
    internal partial struct macs {}
    [GoBoxViews] internal partial struct rec {}
    public partial interface Stringer {}
    [GoBoxViews] [GoValueClone("peer")] public partial struct Conn {}
    public partial struct addr {}
    public partial struct be16 {}
    public partial struct grid {}
    [GoBoxViews] public partial struct inner {}
    public partial struct key {}
    public partial struct mac {}
    public partial struct num {}
    [GoBoxViews] public partial struct pairOf {}
    public partial struct words {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸInlineArrayNamedTypesꓸwire() => builtin.initPackage(typeof(InlineArrayNamedTypes.wire_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.frame)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛframe;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛframe {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void swap(this ж<frame> Ꮡf) => main_package.swap⁔(Ꮡf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static mac val(this frame fʗp) => main_package.val⁔(fʗp);
}
// </MethodForwarders>
