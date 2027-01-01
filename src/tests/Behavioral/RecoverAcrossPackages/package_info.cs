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
[assembly: GoImplement<doFunc, go.RecoverAcrossPackages.lib_package.Doer>]
[assembly: GoImplement<go.RecoverAcrossPackages.lib_package.Hook, go.RecoverAcrossPackages.lib_package.Firer>]
[assembly: GoImplement<outer, go.RecoverAcrossPackages.lib_package.Doer>]
[assembly: GoImplement<res, go.RecoverAcrossPackages.lib_package.Doer>(Pointer = true)]
[assembly: GoImplement<wrap, go.RecoverAcrossPackages.lib_package.Closer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA4moICSoICSoICisICSsICSoICSgoKSoKKUgoKUpqKCAAkQoKKAgKKSoICSsICisICSoICSoAALDpSCgoCSguaCgoKCgoKCgoQAYgqAooCigKKAooCigICigKKAooCQooCikKKQopCigKKAooCioJCisJCioJCioJCikJC2gJCigJCigJCigJCigICQooCQooCigKKAooCigKKQkKKQkKKQkLagkKKAkKKgkKKAoJCigLaAkKKAkKKAkKKAkKKAkKKAkKKQtoCAooCAooCAooCAooCAtqKioqKioqKyoqKioqKioqKyoqKipJKCgpSCgoK2lII=", "66-66:1;79-79:1;86-86:2;87-87:3;88-88:4;89-89:5;90-90:6;91-91:7;92-92:8;93-93:9;94-94:10;95-95:11;96-96:12;97-97:13;98-98:14;99-99:15;100-100:16;101-101:17;102-102:18;103-103:19;104-104:20;105-105:21;106-106:22;109-109:23;109-109:23.1;110-110:24;110-110:24.1;111-111:25;111-111:25.1;112-112:26;112-112:26.1;113-113:27;113-113:27.1;114-114:28;114-114:28.1;115-115:29;116-116:30;117-117:31;118-118:32;119-119:33;120-120:34;120-120:34.1;121-121:35;121-121:35.1;122-122:36;122-122:36.1;125-125:37;126-126:38;127-127:39;128-128:40;129-129:41;132-132:42;133-133:43;134-134:44;135-135:45;136-136:46;137-137:47;138-138:48;141-141:49;142-142:50;143-143:51;144-144:52;145-145:53;148-148:54;149-149:55;150-150:56;151-151:57;152-152:58;153-153:59;154-154:60;155-155:61;156-156:62;157-157:63;158-158:64;159-159:65;160-160:66;161-161:67;162-162:68;163-163:69;164-164:70;165-165:71;166-166:72;167-167:73;168-168:74", "103=RecoverAcrossPackages/lib.Guard.CloseAs;125=RecoverAcrossPackages/lib.Hook.Fire;127=RecoverAcrossPackages/lib.Hook.With;155=main.res.clean;164=main.res.calls", "", "269:25,273:25,277:25,281:25,309:25,319:31,421:25,486:25,528:31,534:31,539:31,544:35,549:31,554:31", "146:42,147:9,376:51,377:17,382:51,383:17,388:51,389:17,394:51,395:17,401:51,402:17,407:51,408:17,434:51,435:17,441:51,442:17,448:93,449:17")]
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
    internal partial struct main_cases {}
    internal partial struct outer {}
    internal partial struct res {}
    internal partial struct wrap {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸRecoverAcrossPackagesꓸlib() => builtin.initPackage(typeof(RecoverAcrossPackages.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
