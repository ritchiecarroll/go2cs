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
[assembly: GoDynamicTypeLift("7374727563747b7020756e736166652e506f696e7465723b206e20696e743b206320696e747d", "fieldStores_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<sliceHeader, wholeStores_type>]
[assembly: GoImplicitConv<wholeStores_type, sliceHeader>]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(eface))]
[assembly: GoFieldAccess(typeof(fieldStores_type))]
[assembly: GoFieldAccess(typeof(first))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(numHeader))]
[assembly: GoFieldAccess(typeof(reflect_package.SliceHeader))]
[assembly: GoFieldAccess(typeof(reflect_package.StringHeader))]
[assembly: GoFieldAccess(typeof(second))]
[assembly: GoFieldAccess(typeof(sliceHeader))]
[assembly: GoFieldAccess(typeof(stringHeader))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ADp2ooKCgoKCpoKCgqaSlJSgpJaUoKSigqagpKCklJSw5KKQkoC2oJCQlJSUlJSUlLCkoKSgpKAACASilIKCgpSCgoKUkICAgJKCgoKClIKygoKUgoKClIKCgoKUgICAkoCAgJKAgICSgoKClJCAgJKQgICSkICAgJKQgICAkpCAgJKCgoKUkICAgJKQgICgkJKQgICSkICAkoKygpSSssKUkoKCgqKUkoKClJSAgICSgICAgICSkICAgJKQgICSkoKCgqKUkICAgJKCgoqUkpLKlJKCipSCgoKUkICAgAANBqKUgICAgJKAgICSgICAgJKAgICAkoCAgICSgICAgJKAgICSkICAgJKCgoKClICAgJKCgoKCgpSCsoKClIKCgoKClIKCgoKClIKCgoKUgoKCgoKCgpSCgoKCgoKUgoKCgoKCgpSCspKCgoKClIKIgoKCgoKClIKCgoKCgoKUgoKCgoKUgoKClIKCgoKClIKCgoKCgoKUgICSgICSgoCAgICSgoKCgoKClIKCgoKClICAgJKAgICSgICAgJKAgICAkoCAgICSgoKCgpSAgICSgICAgJKCgoiUgoKCgoKCgoKUgICAgIC2goKC", "69-73:1;104-104:1;105-105:2;108-108:1;133-137:1;138-142:2;143-143:3;144-149:4;150-155:5;156-160:6;161-166:7;167-167:8;168-168:9;169-169:10;170-174:11;175-175:12;176-176:13;177-177:14;178-178:15;179-179:16;180-184:17;185-185:18;186-186:19;186-186:19.1;187-187:20;188-188:21;189-193:22;194-198:23;199-205:24;206-212:25;213-213:26;214-214:27;215-215:28;216-216:29;217-223:30;224-224:31;225-233:32;234-242:33;243-251:34;252-256:35;257-257:36;263-263:1;264-264:2;265-265:3;266-266:4;267-267:5;268-268:6;269-269:7;270-270:8;271-276:9;277-277:10;278-284:11;285-290:12;291-297:13;298-304:14;305-310:15;311-319:16;320-327:17;328-336:18;337-345:19;346-358:20;359-367:21;368-374:22;375-379:23;380-386:24;387-395:25;396-396:26;397-397:27;398-398:28;399-399:29;400-407:30;408-414:31;415-415:32;416-416:33;417-417:34;418-418:35;419-419:36;420-425:37;426-426:38;427-427:39;428-435:40;436-445:41;446-446:42", "", "", "", "71:39,72:9,148:47,149:9")]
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
    internal partial struct eface {}
    internal partial struct embedded {}
    internal partial struct fieldStores_type {}
    [GoBoxViews] internal partial struct fieldStores_x {}
    internal partial struct first {}
    internal partial struct headerPointer {}
    internal partial struct holder {}
    internal partial struct nested {}
    [GoBoxViews] internal partial struct numHeader {}
    internal partial struct numPointer {}
    [GoBoxViews] internal partial struct second {}
    internal partial struct sliceHeader {}
    internal partial struct stringHeader {}
    internal partial struct wholeStores_type {}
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
    // </ImportInitializers>
}
