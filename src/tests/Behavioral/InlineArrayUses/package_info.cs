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
[assembly: GoDynamicTypeLift("7374727563747b41205b325d5b325d75696e7431363b204220696e74387d", "Zero_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Sum, Setter>(Pointer = true)]
[assembly: GoImplement<Sum, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayAnonymous("fe6088e2c09eb623")]
[assembly: go.golib.GoInlineArrayKeys(6, "062d1e0ac62b1f10")]
[assembly: go.golib.GoInlineArrayType("First")]
[assembly: go.golib.GoInlineArrayType("In")]
[assembly: go.golib.GoInlineArrayType("S")]
[assembly: go.golib.GoInlineArrayType("Zero")]
[assembly: go.golib.GoInlineArrayType("Zero2")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(First))]
[assembly: GoFieldAccess(typeof(In))]
[assembly: GoFieldAccess(typeof(S))]
[assembly: GoFieldAccess(typeof(Zero))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 355, 9, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AB0woKKSoICiABUqgqbCgpSkgICiooKUgpKgAAoOgoKCxoKCgoLkgoKCgoKClJSCgoKClJSCgpSUgoKCppSCopSClJSAgICAkoCAkoCAgJKCgICSgICSgoCAgICSgICSgICSgICSgoCAkoCggICSgICSgICAkoCAgJKAgJKAgICAkoKkgpSUgICAgJKAgICAkoCAkoCQgKKCxICAgJKCgoKCgpSAgICAkoCAgICSgICAgJKAgICAgJKAgICQgICSgICAkICSgJCQgJKCgpCAkoKUgICAgICSgICAkoKCgoKClIKClIaAgJKCgpSGgoKClIaAgJKCgICSgoKCgoCAgICAkoCAkoCAkoCAkoCAkoKCgpSUgICAgICSgoKCgoKUgICSgICSgoKUgICShoCAgJKCgpSAgJKGhoKClICAgJKCgoKCgpSCgoCAgICCopCClICAkoKCiIKCgoKUgoKCgoKClIKCgoKCgpSCgoKCgoKUlICAgICS", "73-77:1;86-93:1;94-101:2;102-107:3;108-115:4;116-124:5;125-125:6;126-126:7;127-127:8;128-128:9;129-129:10;130-130:11;131-131:12;132-132:13;133-133:14;134-134:15;135-135:16;136-136:17;137-137:18;138-138:19;139-139:20;140-140:21;141-141:22;142-142:23;143-143:24;144-151:25;152-152:26;153-153:27;154-154:28;155-155:29;156-158:30;159-159:31;160-166:32;167-167:33;168-168:34;169-169:35;170-170:36;171-171:37;171-171:37.1;172-172:38;172-172:38.1;173-173:39;173-173:39.1;174-179:40;176-176:40.1;180-180:41;181-181:42;182-182:43;183-183:44;184-188:45;186-186:45.1;189-192:46;193-195:47;196-196:48;197-200:49;201-203:50;204-208:51;209-211:52;212-212:53;213-213:54;214-214:55;215-215:56;216-216:57;217-217:58;218-218:59;219-219:60;220-220:61;221-221:62;222-222:63;223-223:64;224-230:65;231-231:66;232-238:67;239-239:68;240-240:69;241-244:70;245-245:71;246-248:72;249-249:73;250-253:74;254-254:75;255-257:76;258-260:77;261-264:78;265-265:79;266-272:80;273-279:81;275-277:81.1;280-280:82;281-281:83;282-292:84;293-300:85;301-308:86;309-318:87;319-319:88", "138=main.Sum.With", "", "", "111:39,112:9,345:79,346:13")]
[assembly: GoPositionMap("places.go", "places.cs", "AB4wgpCCgoKCgoKCgoKmgoKCgtSCgoKUgoKUgoKCgoKUgoKClIKCgoKClIKCgpSCgoKUgoKCgoKCgoK0gICSgoKCgoKUgICSgoKCxpSClKSUgoKCgpSCgoKClIKCgoKClIKCgoKCgoKC", "32-36:1;44-47:1;48-51:2;52-58:3;59-63:4;64-70:5;71-75:6;76-80:7;81-90:8;91-91:9;92-98:10;99-99:11;100-107:12;108-114:13;116-120:14;121-126:15;127-133:16;134-143:17", "", "", "", "41:43,42:9")]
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
    internal partial interface num<ΔT> {}
    [GoValueClone("A", "B")] internal partial struct main_y {}
    public partial interface Setter {}
    [GoBoxViews] public partial struct First {}
    [GoBoxViews] public partial struct In {}
    [GoBoxViews] public partial struct S {}
    public partial struct Sum {}
    [GoBoxViews] public partial struct Zero {}
    public partial struct Zero2 {}
    [GoBoxViews] public partial struct Zero_T {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸhashꓸcrc32() => builtin.initPackage(typeof(hash.crc32_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    // </ImportInitializers>
}
