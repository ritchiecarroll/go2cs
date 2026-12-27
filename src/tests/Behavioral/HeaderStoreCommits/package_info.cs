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
[assembly: GoFieldAccess(typeof(embedView))]
[assembly: GoFieldAccess(typeof(fieldStores_info))]
[assembly: GoFieldAccess(typeof(fieldStores_type))]
[assembly: GoFieldAccess(typeof(first))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(numHeader))]
[assembly: GoFieldAccess(typeof(recordView))]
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
[assembly: GoPositionMap("main.go", "main.cs", "AEaQAaKCgoKCgqaCgoKmgpSUoKSWlKCkooKmoKSgpJSUsOSikJKAtqCQkJSUlJSUlJSwpKCkoKSgAAgEopSCgoKUgoKClJCAgICSgoKCgpSCsoKClIKCgpSCgoKClICAgJKAgICSgICAkoKCgpSQgICSkICAkpCAgICSkICAgJKQgICSgoKClJCAgICSkICAoJCSkICAkpCAgJKCsoKUkrLClJKCgoKilJKCgpSUgICAkoCAgICAkpCAgICSkICAkpKCgoKilJCAgICSgoKKlJKSypSSgoqUgoKClJCAgIAAEgailICAgICSgICAkoCAgICSgICAgJKAgICAkoCAgICSgICAkpCAgICSgoKCgpSAgICSgoKCgoKUgrKCgpSCgoKCgpSCgoKCgpSCgoKClIKCgoKCgoKUgoKCgoKClIKCgoKCgoKUgrKSgoKCgpSCiIKCgoKCgpSCgoKCgoKClIKCgoKClIKCgpSCgoKCgpSCgoKCgoKClICAkoCAkoKAgICAkoKCgoKCgpSCgoKCgpSAgICSgICAkoCAgICSgICAgJKAgICAkoKCgoKUgICAkoCAgICSgoKIlIKCgoKCgoKClIKCgoKCgoKClIKCgoKClIKCgoKCgoKUmIKCgoKCgoKCgoKCgpSCioKCgoKCgoKCgoKClJSCgoKCgoKCgpSCgoKCgoKClICAgICAAAsYlJCUkJSQyKKAgICAkoKCgoKClIKCgoKUgoKCgpKCgpSCgoKClIKCgoKClIKCgoKUgoKCgoKUgoCAkoKClIKCgoKClIKCgpSCgoKUgICAkoCAgJKAgICSgICSgICSgoKCgoKCgpSCgoKClIKCgoKCuIKCgoI=", "82-86:1;117-117:1;118-118:2;121-121:1;146-150:1;151-155:2;156-156:3;157-162:4;163-168:5;169-173:6;174-179:7;180-180:8;181-181:9;182-182:10;183-187:11;188-188:12;189-189:13;190-190:14;191-191:15;192-192:16;193-197:17;198-198:18;199-199:19;199-199:19.1;200-200:20;201-201:21;202-206:22;207-211:23;212-218:24;219-225:25;226-226:26;227-227:27;228-228:28;229-229:29;230-236:30;237-237:31;238-246:32;247-255:33;256-264:34;265-269:35;270-270:36;276-276:1;277-277:2;278-278:3;279-279:4;280-280:5;281-281:6;282-282:7;283-283:8;284-289:9;290-290:10;291-297:11;298-303:12;304-310:13;311-317:14;318-323:15;324-332:16;333-340:17;341-349:18;350-358:19;359-371:20;372-380:21;381-387:22;388-392:23;393-399:24;400-408:25;409-409:26;410-410:27;411-411:28;412-412:29;413-420:30;421-427:31;428-428:32;429-429:33;430-430:34;431-431:35;432-432:36;433-438:37;439-439:38;440-440:39;441-448:40;449-458:41;459-468:42;469-475:43;476-486:44;489-502:45;503-523:46;524-533:47;534-542:48;543-543:49;566-566:1;567-573:2;574-579:3;580-588:4;589-594:5;595-601:6;602-607:7;608-614:8;615-620:9;616-616:9.1;621-627:10;628-632:11;633-637:12;638-638:13;639-639:14;640-640:15;641-641:16;642-642:17;643-651:18;652-657:19;658-664:20", "", "", "", "83:39,84:9,159:47,160:9")]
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
    [GoBoxViews] internal partial struct embedView {}
    internal partial struct embedded {}
    [GoBoxViews] [GoLocalName("info")] internal partial struct fieldStores_info {}
    internal partial struct fieldStores_type {}
    [GoBoxViews] internal partial struct fieldStores_x {}
    internal partial struct first {}
    internal partial struct headerPointer {}
    internal partial struct holder {}
    internal partial struct names {}
    internal partial struct nested {}
    [GoBoxViews] internal partial struct numHeader {}
    internal partial struct numPointer {}
    [GoBoxViews] internal partial struct recordView {}
    [GoBoxViews] internal partial struct second {}
    [GoBoxViews] internal partial struct sliceHeader {}
    internal partial struct stringHeader {}
    internal partial struct wholeStores_type {}
    internal partial struct Δrecord {}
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
