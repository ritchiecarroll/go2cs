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
[assembly: GoFieldAccess(typeof(bodyErr))]
[assembly: GoFieldAccess(typeof(txn))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 390, 9, 0)]
[assembly: GoBoundedGoroutine("main.cs", 410, 9, 1)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("keptpanic.go", "keptpanic.cs", "AAoalICApIKCgpSmgpSCgoCSgoKCpoKUgoKCgoKmgoKUgoKUgpSCgJKCgpSCgoCSgoKmgoKAkoKCpoKAkoKUgoKmgoKCooKCgqaC6oKCgoKUpoKCpoLYlIKigoKmlIKCoqKClLS0pPimgoKigoK4gqKCgriCoqaCooKCuIKigqaCooKmgoKigoK4gqKCpoKigqaCooKmgqKCpoKigqaCooKmgqKCpoKigqaCooKmgqKCpoKCooKmgoKigqaCgqKCpoKCooKmgqKCgICQkoK4gqKCgICQkoK4gJKAkoKApIKSooKmkqKmkqKCpoKSgICAkqKClIKCgoKCgJKigoKmgoKCgoKCooKUgoKCgoCSgJKigpQ=", "18-24:1;30-30:1;41-47:1;60-60:1;66-69:1;67-67:1.1;74-78:1;75-75:1.1;82-82:1;92-102:1;109-115:1;158-165:1;166-173:2;174-178:3;179-186:4;187-192:5;193-198:6;199-207:7;208-213:8;214-219:9;220-225:10;226-231:11;232-237:12;238-243:13;244-249:14;250-255:15;256-261:16;262-267:17;268-274:18;275-281:19;282-288:20;289-295:21;296-304:22;299-299:22.1;299-299:22.1.1;305-313:23;308-308:23.1;308-308:23.1.1;314-314:24;315-315:25;317-317:26;320-325:27;326-330:28;331-336:29;338-344:30;339-339:30.1;347-357:31;349-349:31.1;360-367:32;369-376:33;370-370:33.1;371-371:33.2", "", "71=Invoke/1/1/3;81=Invoke/1/1/4;441=Invoke/1/1/6;485=Invoke/1/1/7", "56:17,104:21,149:21", "19:43,20:9,31:44,32:9,44:45,45:9,63:47,64:9,72:55,73:13,82:59,83:13,91:47,92:9,124:47,125:9,376:63,377:21,392:63,393:21,443:53,444:13,459:53,460:13,486:53,487:13,489:53,490:13", "", "95-99:iterWraps.func1-range1:iterWraps.func1;130-133:panicBesideDefer-range1;140-152:leaveNested-range1;141-151:leaveNested-range2;160-163:keptPanics.func1-range1:keptPanics.func1;168-171:keptPanics.func2-range1:keptPanics.func2;176-176:keptPanics.func3-range1:keptPanics.func3;181-184:keptPanics.func4-range1:keptPanics.func4;189-190:keptPanics.func5-range1:keptPanics.func5;195-196:keptPanics.func6-range1:keptPanics.func6;202-205:keptPanics.func7-range1:keptPanics.func7;210-211:keptPanics.func8-range1:keptPanics.func8;216-217:keptPanics.func9-range1:keptPanics.func9;222-223:keptPanics.func10-range1:keptPanics.func10;228-229:keptPanics.func11-range1:keptPanics.func11;234-235:keptPanics.func12-range1:keptPanics.func12;240-241:keptPanics.func13-range1:keptPanics.func13;246-247:keptPanics.func14-range1:keptPanics.func14;252-253:keptPanics.func15-range1:keptPanics.func15;258-259:keptPanics.func16-range1:keptPanics.func16;264-265:keptPanics.func17-range1:keptPanics.func17;271-272:keptPanics.func18-range1:keptPanics.func18;278-279:keptPanics.func19-range1:keptPanics.func19;285-286:keptPanics.func20-range1:keptPanics.func20;292-293:keptPanics.func21-range1:keptPanics.func21;298-302:keptPanics.func22-range1:keptPanics.func22;307-311:keptPanics.func23-range1:keptPanics.func23;322-323:keptPanics.func27-range1:keptPanics.func27;328-328:keptPanics.func28-range1:keptPanics.func28;333-334:keptPanics.func29-range1:keptPanics.func29;341-342:keptPanics.func30-range1:keptPanics.func30;351-354:keptPanics.func31-range1:keptPanics.func31;363-364:keptPanics.func32-range1:keptPanics.func32;373-374:keptPanics.func33-range1:keptPanics.func33")]
[assembly: GoPositionMap("main.go", "main.cs", "ABU+hIKCgrimhIKCgrimgoKCyoSSgoK4poKCsoCAgICCgpCClLKAgICAgoKQgpSSgICAgIKCkIKkpqKAgICAgoKCkIKmgoKCgoKCgICAkIKCgoKCkIKCpqKigICAgIKCkIKAgICCgpCCgICAgoKQgqaygICAgJCCgoCUgoKQgICSpoKCgoCAgICCgICAgIKCkIKQgoKUpoKAgIKCgICAgICCgpCAlIKQgICSlIKCpoCCgoCAgICAgpSktICApMSCkICAkqaCgoKCgICAkICAgoKQgqaCgoKAgICAgoCAgICCgoCUgoCUgpCAgICQgICSkIKmgqKApJaCgoKigqSCooKAgICClIKmgoKCgoCAgICCgoKCgoKCgpCCgqaCgJKAgICAgoKUkIKmgoKAgICAgoKQgoCAgICCkIKmgoKCgoKCkpKSgpKCkoKCgoKCgg==", "33-39:1;45-51:1;65-71:1;78-80:1;84-86:2;90-92:3;99-102:1;112-117:1;124-126:1;127-129:2;130-132:3;137-143:1;150-154:1;151-153:1.1;152-152:1.1.1;162-171:1;164-169:1.1;179-191:1;199-201:1;208-218:1;209-217:1.1;224-224:1;239-239:1;250-258:1;252-257:1.1;264-264:1;265-269:2;275-277:1;278-279:2", "", "", "", "369:49,370:13,424:42,425:9", "", "224-224:keptDefer-range1;233-234:keptPark-range1;238-240:keptPark-range2")]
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
    internal partial struct bodyErr {}
    internal partial struct box {}
    internal partial struct pair {}
    internal partial struct txn {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
