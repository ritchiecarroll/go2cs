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

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 56, 5, 1)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAcugpCkgoKClIKClKSUkqaUgpSUpoKClJSCgqiCkJKUlP6CAA8msoKUooKAtICSgpSCuIKAkoKUooKUgoKAkoKCgqaCgoKChIKClJSCgoKClIKCgoCSgoKClIKCgoKClIKCgpSCgoKCgoKmgoKCgoCSgpSCpoKCgoKCkJKCgoKmgoKCgoKUlIKClIKCgoCSgoKmgoKCgoCSlIKogoKCgoKCkoKigpSCgqaCgoCSgoKSgqKClIKmgoKAkoKCkoKigpSC", "24-24:1;35-55:1;39-41:1.1;43-51:1.2;66-66:2;102-108:1;104-104:1.1;106-106:1.2;116-116:1;125-129:1;126-126:1.1;135-147:1;137-144:1.1;139-142:1.1.1;153-156:1;154-154:1.1;162-168:1;163-166:1.1;173-177:1;182-189:1;184-188:1.1;185-185:1.1.1;194-201:1;196-200:1.1;198-198:1.1.1;207-213:1;208-211:1.1;219-223:1;221-221:1.1;228-234:1;230-233:1.1;231-231:1.1.1;240-244:1;245-252:2;257-260:1;258-258:1.1;261-267:2;272-275:1;273-273:1.1;276-282:2", "", "129=Invoke/1/1/4;141=Invoke/1/1/12;144=Invoke/1/1/3;158=Invoke/1/1/3;169=Invoke/1/1/6;180=Invoke/1/1/4;189=Invoke/1/1/7;191=Invoke/1/1/4;203=Invoke/1/1/7;205=Invoke/1/1/4;220=Invoke/1/1/3;231=Invoke/1/1/4;242=Invoke/1/1/6;244=Invoke/1/1/3;260=Invoke/1/1/7;281=Invoke/1/1/6;301=Invoke/1/1/6", "26:21,98:25,140:17,142:21,145:29,150:21,157:17,168:17,181:21,182:21,190:21,204:21,221:25,232:21,243:21,256:21,262:21,283:21,303:21", "10:50,11:9,29:46,30:13,34:46,35:13,99:65,100:17,116:49,117:9,130:56,131:13,143:59,144:13,159:55,160:13,170:62,171:13,192:68,193:17,208:68,209:17,219:51,220:9,233:58,234:13,245:56,246:17,276:58,277:13,296:56,297:13", "", "248-249:iteratorRecovers.func2-range1:iteratorRecovers.func2;264-265:iteratorReplaces.func2-range1:iteratorReplaces.func2;279-280:iteratorPanics.func2-range1:iteratorPanics.func2")]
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
    internal partial struct recoveredFurtherOut_arms {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}
