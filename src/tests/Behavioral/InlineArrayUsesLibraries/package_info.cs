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
[assembly: GoDynamicTypeLift("7374727563747b41205b325d496e6c696e654172726179557365734c69627261726965732e50743b20422075696e74387d", "S_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayAnonymous("60caa4c0ff760da9")]
[assembly: go.golib.GoInlineArrayKeys(4, "1f1cdb3067ea3bc0")]
[assembly: go.golib.GoInlineArrayType("Pt")]
[assembly: go.golib.GoInlineArrayType("S")]
[assembly: go.golib.GoInlineArrayType("S2")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Pt))]
[assembly: GoFieldAccess(typeof(S))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 382, 13, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ACc8gICigoKygpSkoAAVJoKCtoCAopSCgoKCAAgSAAsWgoKCkoLGgoKUlIKCgoKAgLKAgICSgoKCgpSGgoKUgoKUgoKClICQkoCAkJKAgJKAgIDAkoCAgICAkoKCooKmlIKCgoKUlIKCooKUlIKCgpSClIKCspCkgpSUgICAgJKAoICAkoKCgpSCgoKCgqaUgICSgoKCgoKClIKClIKCgoKCgoKUgICAkoCAgICAkoKCgoKCgoKClIKCgoKCgoKUgoKCgoKCgoKUgoKCgoKClIKCgoKCgpSCgoKClIKClIKCgoKAgICUgpSCgoKCgoKUgoKAgICAgoKQgoCAgICCgpCClIKCgoKClJSCgoKCgpSCgICAkoKAgICSgICSgICSgICSgoKCgpSAgJKAgICSgICAkoKCgpSCgoKCgqaUgoKClJSCgpSGgICAkoaGhoCAgICAkoKQgICSlIKQkoKClIKCgpSCgoKCgrg=", "93-97:1;108-108:1;109-109:2;110-115:3;116-118:4;119-122:5;123-126:6;127-131:7;132-132:8;133-133:9;134-134:10;135-135:11;136-136:12;137-145:13;146-146:14;147-153:15;154-161:16;162-169:17;170-179:18;173-173:18.1;180-180:19;181-181:20;182-182:21;183-186:22;187-196:23;197-197:24;198-205:25;206-209:26;210-218:27;219-219:28;220-220:29;221-230:30;231-239:31;240-249:32;250-257:33;258-265:34;266-271:35;272-275:36;276-284:37;280-280:37.1;285-292:38;286-286:38.1;293-302:39;295-297:39.1;298-300:39.2;303-311:40;312-318:41;319-319:42;320-320:43;321-321:44;322-322:45;323-323:46;324-324:47;325-325:48;326-331:49;332-332:50;333-333:51;334-334:52;335-339:53;340-349:54;350-356:55;357-360:56;361-363:57;364-364:58;365-367:59;368-370:60;371-373:61;374-374:62;375-378:63;376-376:63.1;379-384:64;380-380:64.1;385-389:65;390-396:66", "181=main.Pt.Sum", "", "", "124:39,125:9,532:53,533:13")]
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
    [GoValueClone("V")] public partial struct Gen<T> {}
    public partial struct Grid {}
    public partial struct Hash {}
    public partial struct Kind {}
    [GoValueClone("L")] public partial struct Outer {}
    public partial struct Pt {}
    public partial struct Row {}
    [GoBoxViews] public partial struct S {}
    [GoBoxViews] public partial struct S2 {}
    public partial struct S_T {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸhmac() => builtin.initPackage(typeof(crypto.hmac_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha256() => builtin.initPackage(typeof(crypto.sha256_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsubtle() => builtin.initPackage(typeof(crypto.subtle_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸhashꓸmaphash() => builtin.initPackage(typeof(hash.maphash_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
