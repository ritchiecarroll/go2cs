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
[assembly: GoDynamicTypeLift("7374727563747b4465762075696e7436343b204d6f64652075696e7433323b204174696d204172726179426568696e6454776f506f696e746572732e54733b20556e75736564205b335d696e7436347d", "Tstatᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4b205b325d696e7433327d", "Named_In")]
[assembly: GoTypeAlias("Tstat", "go.main_package.Tstatᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayAnonymous("b01c1a52238a60b9")]
[assembly: go.golib.GoInlineArrayAnonymous("e341d68d617dffe9")]
[assembly: go.golib.GoInlineArrayKeys(5, "78878011274c81d1")]
[assembly: go.golib.GoInlineArrayType("Named")]
[assembly: go.golib.GoInlineArrayType("Ts")]
[assembly: go.golib.GoInlineArrayType("rec")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Held))]
[assembly: GoFieldAccess(typeof(Named))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(rec))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ACxclJaigsqCgoKmgtSCgoKUgoKAgJKAgJKAgJKCgICSgICAkoKCgpSAgJKCgoKUlICAgJKAgJKAgJKAgJKAgJKAgJKCgpSCgoKUgICSgoKClIKEloKCgoLEgoKClIKCgoK0goKUgNKGgpKCgrSCgpSCgoKUkg==", "59-63:1;74-74:1;75-75:2;76-76:3;77-77:4;78-78:5;79-79:6;80-84:7;85-85:8;86-92:9;93-93:10;94-94:11;95-95:12;96-96:13;97-97:14;98-98:15;99-102:16;103-107:17;108-108:18;109-113:19;114-118:20;121-125:21;126-130:22;132-136:23;137-140:24;141-141:25;142-144:26;146-150:27;151-154:28;155-159:29;160-160:30", "", "", "", "59:39,60:9")]
[assembly: GoPositionMap("parameter.go", "parameter.cs", "ABUuoKSgyICA5IKCgpSCgoKCgICSgoKCgoKCgoKCgoKCgoKCgoKSgpKSgoKCgsqAgKSUgICmgoKUgsKigoKCgoKCgICSoqKigoKQgJKygoKQgJI=", "38-38:1;39-39:2;40-40:3;44-44:4;48-48:5;51-51:6;52-52:7;53-53:8;55-55:9;58-58:10;60-60:11;61-61:12;64-64:13;91-91:1;97-97:2;101-101:3")]
// </GoSourcePositionMaps>

namespace go;

[GoPackage("main")]
[GoPlatformExclusive("linux")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct holder {}
    [GoLocalName("h")] internal partial struct main_h {}
    internal partial struct parameter_type {}
    internal partial struct rec {}
    public partial struct Arr {}
    [GoBoxViews] [GoValueClone("a")] public partial struct Held {}
    public partial struct Named {}
    public partial struct Named_In {}
    public partial struct Plain {}
    public partial struct Ts {}
    public partial struct Tstatᴛ1 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    // </ImportInitializers>
}
