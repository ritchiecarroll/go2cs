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

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(reflect_package.SliceHeader))]
[assembly: GoFieldAccess(typeof(reflect_package.StringHeader))]
[assembly: GoFieldAccess(typeof(sliceHeader))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("capacity.go", "capacity.cs", "ABIogoKCkoKUkoKUkoKCgpSSgpSSgpSSgoKUgoKClIKCgpSCgoKUkoKCgoKClIKCgoKCgoKClJKCgoKCgpSSgoI=", "23-26:1;27-30:2;31-36:3;37-40:4;41-44:5;45-49:6;50-54:7;55-59:8;60-64:9;65-72:10;73-82:11;83-90:12;91-95:13")]
[assembly: GoPositionMap("main.go", "main.cs", "ACZWgqSCgoKmgpaigoKCgqaigoKCgqaigoKCpoKCgoKCqKKCgoKC+IKsoqiygoKCgoL2gq6igoKCgoKogqiCgoKCgoKCgqaClIKCgoKClIKCuMqCgoKClICAkoKCgoKAgJKCgICSgoaCgoKSlJSCgpSCgoKUgoKUgoKClIKCgoKUgoKClIKCqJKCgoKClJKCgoKCgpSCgoKCgoKClJKCgpSSgoKClIKCgqiCgoKCgqaCkoKClJaCgoKUgoKCgoKCqIKCgoKClIKCgoKCgoKClKiCgoKCgpSCgoKCgqaEooKSgoK2koKCgpS0goKCgoKCAAoWkpKmAAoS", "47-51:1;179-179:1;180-180:2;181-181:3;182-182:4;183-183:5;184-184:6;185-185:7;186-186:8;187-187:9;188-190:10;191-196:11;197-197:12;199-202:13;203-207:14;208-211:15;212-216:16;217-222:17;223-227:18;228-231:19;234-240:20;241-248:21;249-257:22;258-262:23;263-268:24;269-273:25;276-282:26;284-284:27;285-285:28;286-289:29;293-297:30;298-305:31;308-314:32;315-326:33;329-335:34;336-342:35;348-352:36;354-361:37;362-369:38", "", "", "", "44:40,45:9")]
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
    internal partial struct byteSlice {}
    internal partial struct byteString {}
    internal partial struct embeddedStringToBytes_type {}
    internal partial struct fieldStringToBytes_type {}
    [GoBoxViews] internal partial struct holder {}
    internal partial struct inner {}
    internal partial struct int32Pair {}
    internal partial struct numberHeader {}
    internal partial struct sliceHeader {}
    internal partial struct stringHeader {}
    internal partial struct threeWords {}
    public partial struct Header {}
    public partial struct Name {}
    public partial struct Tags {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
