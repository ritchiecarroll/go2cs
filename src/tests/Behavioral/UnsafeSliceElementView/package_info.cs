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
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(4, "18450e9cfa28a999")]
[assembly: go.golib.GoInlineArrayType("Grid23")]
[assembly: go.golib.GoInlineArrayType("Grid24")]
[assembly: go.golib.GoInlineArrayType("Key3")]
[assembly: go.golib.GoInlineArrayType("Key4")]
[assembly: go.golib.GoInlineArrays("wide")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ConfigA))]
[assembly: GoFieldAccess(typeof(EnvB))]
[assembly: GoFieldAccess(typeof(Grid24))]
[assembly: GoFieldAccess(typeof(Key4))]
[assembly: GoFieldAccess(typeof(LimitsA))]
[assembly: GoFieldAccess(typeof(LimitsB))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AG3AAYKCgqaClJaCgoKCgoK4gpSmgoKCpoKCgoKUgoKClIKCgpSCgoKCgoKUgoKCgoKUgoKCgoKUgoKCgpSCgoKClIKCgoKClIKCgoKClIKCgoKUgoKCgoKCgpSCgoKCgpSUgoKCgoKCgoKClIKCgoKSgrSCgoKCggAIBIKCgpSCgoKCgpSCgoKCgoKClIKUgoKCgpSCgoKCgoKUgoKCgoKUgoKCgpSCgoKCgoKClIKCgoKCgpSCgoKClIKCgoKUgoKCgoKClIKCgoIACQaClKSAooCApoKCgoKCAAkM", "97-101:1;110-117:1;131-135:1;136-140:2;141-145:3;146-153:4;154-160:5;161-167:6;168-173:7;174-179:8;180-186:9;187-193:10;194-199:11;200-208:12;209-217:13;218-228:14;229-236:15;233-233:15.1;237-243:16;244-248:17;249-255:18;256-267:19;268-273:20;274-281:21;282-288:22;289-294:23;295-303:24;304-311:25;312-317:26;318-323:27;324-331:28;332-347:29;337-337:29.1;338-343:29.2;344-344:29.3;345-345:29.4;348-358:30;354-354:30.1;355-355:30.2;356-356:30.3", "", "359=fourOrRefused/1/4/1,fourOrRefused/2/4/2,fourOrRefused/3/4/8,fourOrRefused/4/4/9;389=fourOrRefused/1/2/1,wantOrRefused/1/1/2,fourOrRefused/2/2/3", "", "111:39,112:9,123:49,124:9")]
[assembly: GoPositionMap("maps.go", "maps.cs", "ADNugoKCgoKCgoKClIKCgoKCpKaCgoKmgpSCgoKCgoKCgriUgoKCgoKClIKCgoKCgoKCgpSCgoKCgoKUgoKCgoKCgoKUgoKCgoKUgoKCgoIADAaCgoKCgpSCgoKCgpSCsoKCgoKWgoKCpoKCgpQ=", "56-65:1;66-84:2;85-98:3;99-106:4;107-117:5;118-125:6;126-135:7;136-142:8;143-150:9;151-157:10;158-164:11;165-172:12;174-185:13;175-179:13.1", "", "146=DeepEqual/1/2/1,DeepEqual/2/2/1;184=Invoke/1/1/11", "", "185:47,186:13")]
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
    [GoBoxViews] [GoValueClone("Pair")] public partial struct ConfigA {}
    [GoValueClone("Pair")] public partial struct ConfigB {}
    public partial struct EnvA {}
    public partial struct EnvB {}
    public partial struct EnvsB {}
    public partial struct Grid23 {}
    [GoBoxViews] public partial struct Grid24 {}
    [GoValueClone("K")] public partial struct Grid32 {}
    [GoBoxViews] [GoValueClone("K")] public partial struct Grid42 {}
    public partial struct HeadA {}
    public partial struct HeadB {}
    public partial struct Key3 {}
    [GoBoxViews] public partial struct Key4 {}
    [GoValueClone("K")] public partial struct KeyA {}
    [GoValueClone("K")] public partial struct KeyB {}
    [GoBoxViews] public partial struct LimitsA {}
    public partial struct LimitsB {}
    public partial struct ListA {}
    public partial struct ListB {}
    public partial struct NameA {}
    public partial struct NameB {}
    public partial struct NumA {}
    public partial struct NumB {}
    public partial struct PadA {}
    public partial struct PadB {}
    public partial struct PairKeyA {}
    public partial struct PairKeyB {}
    public partial struct Quantity {}
    public partial struct SignedA {}
    public partial struct SignedB {}
    public partial struct Str {}
    public partial struct Strs {}
    public partial struct SwapA {}
    public partial struct SwapB {}
    public partial struct TreeA {}
    public partial struct TreeB {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
