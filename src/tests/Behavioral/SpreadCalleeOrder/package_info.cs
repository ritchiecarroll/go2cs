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
[assembly: GoFieldAccess(typeof(tholder))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAoclIKCpoKCpoKCpoKCpoKCpoKCpoKCpoKCkLaCgqaCgpD6lJSCgqaCguqCgqaCgqaCgoC2goKQtriEopSilKKUopSilKKUopailKKWkpSSlIKUgpaCkLKUgoCSooKWgqKClIKAkpKClIKCgoKC", "38-38:1;43-43:1;48-48:1;53-53:1;63-63:1;96-96:1;101-101:1;153-153:1;156-160:2;157-157:2.1;168-172:3;169-169:3.1", "", "189=Invoke/1/1/4;206=Invoke/1/1/4", "195:21,202:15,211:21", "190:46,191:13,207:46,208:13")]
[assembly: GoPositionMap("pkglevel.go", "pkglevel.cs", "AAkalIKCpoKC6pSCgqi0toKCppS05JTUuqLI1IKCyoKCgg==", "22-22:1")]
[assembly: GoPositionMap("shortcircuit.go", "shortcircuit.cs", "AAkalIKCpoKCpoKCpoKC6oKCpoKCpqKCprKCpoKCpriSlIKSlIKClJSClJSClIKUgpSUgpSUgpSClIKUkpSCgpSUlLS0lJS0tJSCgJKCgg==", "134-137:1;135-135:1.1", "", "149=Invoke/1/1/3", "", "150:69,151:17")]
[assembly: GoPositionMap("spreadleft.go", "spreadleft.cs", "AAkelIKCpoKUgICApIKktKSmgICkgICkgICkgICkgIDogICkgICkgIAACAyAgKSAgKSAgKSAgLTS5sLmgMaUgICApICApICApICApICApIDEgoKUpoDUgoKUooKygoKigqKCooKygoKCgoKilIKClIKUtIKUtIKilIKCgoKCqIKCgoKClLSCkoKUgoKCgqqCgoKCgpSCooKilKKCgqKCwoKygrKCkoKihLKCgsKEgqKCooKCgqKCgqKEgoKigoLChILEprS0gsS0gsSCpKSEtNSkgrS0gpS0tIKUgoCSooKUgg==", "277-281:1;278-278:1.1", "", "457=Invoke/1/1/4", "", "458:56,459:13")]
[assembly: GoPositionMap("spreadthunk.go", "spreadthunk.cs", "AAkclIKC6oLYgICkgICkgoKApIKCgoKCkoKCgoKAkpCQkoKSgoCSkoCSlIKSgoCSkoCSgpS4goKCpoCApICApICApICApJaCoJKkgqKCgqCAkoKClIKCgoKUgoKCgoI=", "46-46:1;47-47:2;47-47:3;51-51:4;53-53:5;59-59:6;61-61:7;87-87:1;94-94:2", "", "", "45:23,50:23,52:23,54:23,66:23,72:23,77:23,80:17,86:17,137:27,157:21", "128:47,129:9")]
[assembly: GoPositionMap("spreadtwice.go", "spreadtwice.cs", "AAgUgICApICApICApICApICA6ICApICAtNDEgPSCgpTCgsKCAAoCgtKC0oKSgsKClrKCAAkCgtKCAAgCgpSAksKC", "61-61:1", "", "", "", "158:51,159:9")]
[assembly: GoPositionMap("vardecl.go", "vardecl.cs", "AAkalIKCpoKCpoKCptiUgoKmlLYACQQACAQADAQACgYACwwACgQACwQACwgACQiSgpTGgoLagoKmgoKCgoKCgoTC0vKSgoKClILCpoKippSywqaUwrY=", "104-104:1;115-118:2")]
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
    internal partial struct acc {}
    internal partial struct holder {}
    internal partial struct lacc {}
    internal partial struct lpt {}
    internal partial struct pacc {}
    internal partial struct sacc {}
    internal partial struct tholder {}
    internal partial struct tval {}
    internal partial struct vmaker {}
    internal partial struct wpair {}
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
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
