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
[assembly: GoFieldAccess(typeof(S))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAkigoKCgoKUpoIAESSigpSUooKUlIKUpIKCgoKCgpSAgICAkoCAgJKAgICAkoCAgJKAgICSgICSgoKClIKCgoKUgICAkoCAgJKCgoKClIKCgoKUgoKCgoKUgICSgoKCgpSCgoKClICAkoKCgpSCgoKCgpSCgoKClJSAgICSgoKClIKCgpSAgICSgoKClIKygoKUgoKCgpSAgICSgoKCgoKClJSAgICSgoKCgoKUgICSgICSgoKCgoKClIKCwpSCgICSgpSAgJKCgpSCgoCAgKS4goKCgoKClICAgJKAgICSgoKCgpSCgoKClIKCgoKUgoKCgoKUgoKCgoKClIKCgoKUgoKCgoK6goKAgICSgICAkoCAgJKAgICSgoKClICAgICSgoKCqJKCkpSAkpKCpqyCgoKCgoKCgpSCgoKCgg==", "18-26:1;65-70:1;71-71:2;72-72:3;73-73:4;74-74:5;75-75:6;76-76:7;77-81:8;82-87:9;88-88:10;89-89:11;90-95:12;96-101:13;102-108:14;109-109:15;110-115:16;116-121:17;122-122:18;123-127:19;128-134:20;135-142:21;143-143:22;144-148:23;149-153:24;154-154:25;155-159:26;160-165:27;166-171:28;172-172:29;173-182:30;183-183:31;184-190:32;191-191:33;192-192:34;193-200:35;201-205:36;206-210:37;207-207:37.1;211-211:38;212-215:39;218-218:40;226-231:1;232-232:2;233-233:3;234-239:4;240-245:5;246-251:6;252-258:7;259-266:8;267-272:9;273-279:10;285-285:1;286-286:2;287-287:3;288-288:4;289-293:5;294-294:6;295-299:7;304-306:8;307-307:9;308-311:10", "", "", "", "11:39,12:9")]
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
    [GoValueClone("A")] public partial struct F {}
    public partial struct G {}
    public partial struct H {}
    public partial struct Q {}
    public partial struct R {}
    [GoBoxViews] [GoValueClone("A")] public partial struct S {}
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
    // </ImportInitializers>
}
