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
[assembly: GoFieldAccess(typeof(first))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(numHeader))]
[assembly: GoFieldAccess(typeof(reflect_package.SliceHeader))]
[assembly: GoFieldAccess(typeof(reflect_package.StringHeader))]
[assembly: GoFieldAccess(typeof(second))]
[assembly: GoFieldAccess(typeof(sliceHeader))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AC5iooKCgoKCpoKCgqaSlJSgpJaUoKSigqagpKCklJSw5KKQkoC2oJCQlJSgpKCkoKSilIKCgpSCgoKUkICAgJKCgoKClIKygoKUgoKClIKCgoKUgICAkoCAgJKAgICSgoKClJCAgJKQgICSkICAgJKQgICAkpCAgJKCgoKUkICAgJKQgICgkJKQgICSkICAkoKygpSSssKUkoKCgqKUkoKClJSAgICSgICAgICSkICAgLailICAgICSgICAkoCAgICSgICAgJKAgICAkoCAgICSgICAkpCAgICSgoKCgpSAgICSgoKClIKCgoKClIKCgoKCgoKUgICSgICSgoCAgICAtoKCgg==", "59-63:1;94-94:1;95-95:2;98-98:1;111-115:1;116-120:2;121-121:3;122-127:4;128-133:5;134-138:6;139-144:7;145-145:8;146-146:9;147-147:10;148-152:11;153-153:12;154-154:13;155-155:14;156-156:15;157-157:16;158-162:17;163-163:18;164-164:19;164-164:19.1;165-165:20;166-166:21;167-171:22;172-176:23;177-183:24;184-190:25;191-191:26;192-192:27;193-193:28;199-199:1;200-200:2;201-201:3;202-202:4;203-203:5;204-204:6;205-205:7;206-206:8;207-212:9;213-213:10;214-218:11;219-225:12;226-234:13;235-235:14;236-236:15;237-237:16;238-238:17", "", "", "", "59:39,60:9,136:47,137:9")]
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
    internal partial struct first {}
    internal partial struct holder {}
    [GoBoxViews] internal partial struct numHeader {}
    [GoBoxViews] internal partial struct second {}
    internal partial struct sliceHeader {}
    internal partial struct stringHeader {}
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
