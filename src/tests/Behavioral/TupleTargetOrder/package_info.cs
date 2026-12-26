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
[assembly: GoImplement<stringer, fmt_package.Stringer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(S))]
[assembly: GoFieldAccess(typeof(box<>))]
[assembly: GoFieldAccess(typeof(cell))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("calls.go", "calls.cs", "ABMugICioJCigoKClIKCgpSCkraCgqKSlIKAgKKUgoKCgpKUgoKCwoKk1IKCgpKUgoKylIKCgICSgpKAkJSUgoKAgJKUgoKAkrKCgoCSgoKCgoKAkpI=", "37-37:1;47-47:1;60-63:2;79-79:3;88-88:4;92-95:5;93-93:5.1;96-101:6;97-97:6.1;102-105:7;103-103:7.1", "", "78=Invoke/1/1/3;133=Invoke/1/1/3;142=Invoke/1/1/5;150=Invoke/1/1/3", "", "134:53,135:13,143:53,144:13,151:53,152:13")]
[assembly: GoPositionMap("main.go", "main.cs", "ABMq2JSAgKKCgoKClIKClIKCpICAooCAooCApIKClKaigpSmgoKCkpSCgpKUgoKSlIKCkpSCgKK0soKygsKUkoKCgpKikoKCkpSCkoKCoKKUgoKCkoKCkpSCgoKSgoKCkoKSkoKSlIKAgpGWlIKAkoKSgqKioqKSgoCSpLS0woKSkpCAkoKmAAgUooKCkqaigoKSpqKCgpKmooKCkg==", "27-27:1;28-28:1;29-29:1;30-30:1;30-30:2;32-32:1;36-36:1;82-82:1;82-82:1.1;108-108:2;108-108:2.1;120-120:3;126-126:4;129-129:5;141-145:6;142-142:6.1;146-146:7;147-147:8;148-148:9;149-149:10;161-164:11;163-163:11.1;168-168:1", "", "201=Invoke/1/1/4;244=Invoke/1/1/3", "", "202:46,203:13,249:47,250:13")]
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
    internal partial struct ages {}
    internal partial struct box<E> {}
    internal partial struct cell {}
    internal partial struct names {}
    internal partial struct stringer {}
    public partial struct E {}
    public partial struct S {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
