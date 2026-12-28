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
[assembly: GoPositionMap("main.go", "main.cs", "AEaQAaKCgoKCgqaCgoKmgpSUoKSWlJSCgqaUlJSUgOSCkJKAuKKAkoKQkoCSgqaAkJCUlJSUlJSUoKSUlPSilIKCgpSCgoKUkICAgJKCgoKClIKygoKUgoKClIKCgoKUgICAkoCAgJKAgICSgoKClJCAgJKQgICSkICAgJKQgICAkpCAgJKCgoKUkICAgJKQgICgkJKQgICSkrKClJCAgJKCsoKUkrLClJKCgoKilJKCgpSUgICAkoCAgICAkpCAgICSkICAkpKCgoKilJCAgICSgoKKlJKSypSSgoqUgoKClJCAgIAAEgailICAgICSgICAkoCAgICSgICAgJKAgICAkoCAgICSgICAkpCAgICSgoKCgpSAgICSgoKCgoKUgrKCgpSCgoKCgpSCgoKCgpSCgoKClIKCgoKCgoKUgoKCgoKClIKCgoKCgoKUgrKSgoKCgpSCiIKCgoKCgpSCgoKCgoKClIKCgoKClIKCgpSCgoKCgpSCgoKCgoKClICAkoCAkoKAgICAkoKCgoKCgpSCgoKCgpSAgICSgICAkoCAgICSgICAgJKAgICAkoKCgoKUgICAkoCAgICSgoKIlIKCgoKCgoKClIKCgoKCgoKClIKCgoKClIKCgoKCgoKUmIKCgoKCgoKCgoKCgpSCioKCgoKCgoKCgoKClJSCgoKCgoKCgpSCgoKCgoKClICAgICAAAsYlJCUkJSQyKKAgICAkoKCgoKClIKCgoKUgoKigpKCgpSCgoKClIKCgoKClIKCgoKUgoKCgoKUgoCAkoKClIKCgoKClIKCgpSCgoKUgICAkoCAgJKAgICSgICSgICSgoKCgoKCgpSCgoKClIKCgoKCuoKUooKCgtaUooKCgoKCAAgIAAgIlKKCgoIACQiUooKCoqSUkpKCgta4goKCgoI=", "82-86:1;117-117:1;118-118:2;123-123:1;125-125:2;126-126:3;131-131:1;156-160:1;161-165:2;166-166:3;167-172:4;173-178:5;179-183:6;184-189:7;190-190:8;191-191:9;192-192:10;193-197:11;198-198:12;199-199:13;200-200:14;201-201:15;202-202:16;203-207:17;208-208:18;209-209:19;209-209:19.1;210-210:20;211-215:21;216-216:22;217-221:23;222-226:24;227-233:25;234-240:26;241-241:27;242-242:28;243-243:29;244-244:30;245-251:31;252-252:32;253-261:33;262-270:34;271-279:35;280-284:36;285-285:37;291-291:1;292-292:2;293-293:3;294-294:4;295-295:5;296-296:6;297-297:7;298-298:8;299-304:9;305-305:10;306-312:11;313-318:12;319-325:13;326-332:14;333-338:15;339-347:16;348-355:17;356-364:18;365-373:19;374-386:20;387-395:21;396-402:22;403-407:23;408-414:24;415-423:25;424-424:26;425-425:27;426-426:28;427-427:29;428-435:30;436-442:31;443-443:32;444-444:33;445-445:34;446-446:35;447-447:36;448-453:37;454-454:38;455-455:39;456-463:40;464-473:41;474-483:42;484-490:43;491-501:44;504-517:45;518-538:46;539-548:47;549-557:48;558-558:49;581-581:1;582-588:2;589-594:3;595-603:4;604-609:5;610-616:6;617-622:7;623-629:8;630-635:9;631-631:9.1;636-642:10;643-647:11;648-652:12;653-653:13;654-654:14;655-655:15;656-656:16;657-657:17;658-666:18;667-672:19;673-679:20;686-694:1;695-710:2;711-720:3;721-728:4;729-737:5", "", "", "", "83:39,84:9,156:47,157:9")]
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
