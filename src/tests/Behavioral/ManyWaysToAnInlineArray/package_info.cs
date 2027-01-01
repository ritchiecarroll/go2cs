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
[assembly: go.golib.GoInlineArrayKeys(4, "5d5fbac1d838579b")]
[assembly: go.golib.GoInlineArrayType("T")]
[assembly: go.golib.GoInlineArrayType("U")]
[assembly: go.golib.GoInlineArrayType("V")]
[assembly: go.golib.GoInlineArrayType("W")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AC5oooKCgoLKgoKCgqaClIKysqKS3JSCgoKCgoKCACUgooKCgoKCtqKCgpTCgoKCgsiCgoKCgoKCACUgooKCgoKCtqKCgpTCgoKCgsiCgoKCgoKCACUgooKCgoKCtqKCgpTCgoKCgsiCgoKCgoKCACUgooKCgoKCtqKCgpTCgoKCgsiCgoKCgoKCACUgooKCgoKCtqKCgpTCgoKCgsiigoKCgoKCgoKCgoKCgoKCgoKCgoKCpoKCgoKCgoKCgoKCgoKCgg==", "63-68:1;75-78:1;93-93:1;94-94:2;95-95:3;96-96:4;97-97:5;98-98:6;99-99:7;100-100:8;101-101:9;102-102:10;103-103:11;104-104:12;105-105:13;106-106:14;108-116:15;117-121:16;122-128:17;139-139:1;140-140:2;141-141:3;142-142:4;143-143:5;144-144:6;145-145:7;146-146:8;147-147:9;148-148:10;149-149:11;150-150:12;151-151:13;152-152:14;154-162:15;163-167:16;168-174:17;185-185:1;186-186:2;187-187:3;188-188:4;189-189:5;190-190:6;191-191:7;192-192:8;193-193:9;194-194:10;195-195:11;196-196:12;197-197:13;198-198:14;200-208:15;209-213:16;214-220:17;231-231:1;232-232:2;233-233:3;234-234:4;235-235:5;236-236:6;237-237:7;238-238:8;239-239:9;240-240:10;241-241:11;242-242:12;243-243:13;244-244:14;246-254:15;255-259:16;260-266:17;277-277:1;278-278:2;279-279:3;280-280:4;281-281:5;282-282:6;283-283:7;284-284:8;285-285:9;286-286:10;287-287:11;288-288:12;289-289:13;290-290:14;292-300:15;301-305:16;306-312:17", "", "144=same/1/1/1;222=same/1/1/1;300=same/1/1/1;378=same/1/1/1;456=same/1/1/1", "", "60:39,61:9")]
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
    internal partial struct way {}
    public partial struct T {}
    public partial struct Ts {}
    public partial struct U {}
    public partial struct V {}
    public partial struct Vs {}
    public partial struct W {}
    public partial struct key {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
