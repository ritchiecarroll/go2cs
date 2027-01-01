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
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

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
[assembly: GoImplement<C, handler>]
[assembly: GoImplement<D, handler>(Pointer = true)]
[assembly: GoImplement<D, handler>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AA8qoICUgoCAgoCSpoKAgIKQkpKmgoCAgpCSpoKAgIKSpoKAgICCoqaCgICCgJKmgoCAgqCSgqaCgICCkICSgqaCgICSkoLqoKKgoqCAoqCAkrCAkqCAopKAgKKggKSCgqKSpoKCopKmgoKigqaCgqKSpoKCopKmgoKigqaCgoKmgoKCpoKCgqaCgoIACQygoqCAlIKCopKmgoKSpoKCopKmgoCAtoKCkqaCgICCkqaCkoCAkpKmoICkgpKCkqaCkoCAkpKmgpKAgJKQkqaCgICCkqaCgqaCgICCkqaCgpKmoICUgoCAgoCSpoKAgIKSpoKCkpCAkoCAgoCSlKaCkICCgqaCkICCoJKC1oKCgJKCgpSCgoCSgoLugoKAkoKWggAQIJCikMiSgoKClIKCgraUgg==", "24-24:1;25-25:2;30-30:1;31-31:2;37-37:1;38-38:2;43-43:1;49-49:1;50-50:2;55-55:1;56-56:2;61-61:1;62-62:2;68-68:1;69-69:2;75-75:1;76-76:2;186-186:1;196-196:1;202-202:1;203-203:2;211-211:1;218-218:1;219-219:2;225-225:1;226-226:2;227-227:3;232-232:1;243-243:1;257-257:1;258-258:2;263-263:1;270-275:1;271-271:1.1;272-272:1.2;273-273:1.3;280-280:1;286-286:1;287-287:2;294-294:1;301-301:1;313-313:1;335-335:1;335-335:2;336-336:3;336-336:4", "95=main.T.clean;109=main.T.cleanr;116=main.T.direct;130=main.T.directr;167=main.A.handle;180=main.B.handle", "", "294:17,390:23,395:23,465:31,479:31", "26:92,27:9,50:112,51:9,80:97,81:9,379:92,380:9,425:112,426:9,445:51,446:13,452:101,453:13,488:46,489:9,497:45,498:9,511:42,512:9")]
[assembly: GoPositionMap("named.go", "named.cs", "AAsYsICWooKClLKCgpSigoKUlICAooCAooCAgKKAgJCigoCAgoKkoKaCgoKCgoKCkqaCgoKCgoKCgraAgNigoqCikqCkgoKikqaCgqKSpoKCkqaCgqKSpoKCkqaCgpKooICAkqCAoqCAkoCAkKKAgJCigICQooCAoJCigICigICQAAwMoKKggJSCgoKmgoKCpoKCopKmgoKikqaCgpKmgoKSpqCkgoKS5oKCkqaCgpKmgoKCpoKCgoKmlIKCkqaCgqaCkICAgoKmgoKSyoKAgJKCpoKAgJKCpoKCgtaCgoKAkqaCgICSgoCSpoKCgICClKaCgICSgqaCkICSgqaCgoKUgqaCkICSkqaCkoCAkpCAkpKmgoCAkoCAkoLWgoKCgJCAgoKUkqaCgICSkqYAECCAgICA", "35-35:1;37-37:1;45-50:1;56-61:1;217-217:1;231-231:1;237-237:1;251-251:1;256-256:1;258-258:2;264-264:1;271-271:1;277-277:1;277-277:2;283-286:2;283-283:1;292-292:1;292-292:2;298-298:1;299-299:2;300-300:3;306-306:1;307-307:2;313-318:1;315-315:1.1;315-315:1.2;324-324:1", "77=main.U.viaLit;97=main.U.withArg;121=main.hook.clean", "469=Interface/1/1/3", "44:17,49:17,55:23,60:17,70:17,155:17,206:17,213:17,220:23,235:17,242:17,347:31,354:27,363:17,368:17,378:31,464:27", "433:52,434:9,506:43,507:9,524:98,525:13")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface handler {}
    internal partial struct funcFieldArg_s {}
    internal partial struct testCase {}
    public partial struct A {}
    public partial struct B {}
    public partial struct C {}
    public partial struct D {}
    public partial struct T {}
    public partial struct U {}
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
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.A)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛA;
[GoMethodHost(typeof(main_package.B)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛB;
[GoMethodHost(typeof(main_package.C)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛC;
[GoMethodHost(typeof(main_package.D)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛD;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛA {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void handle(this A a) => main_package.handle⁔(a);
}
partial class mainᴛB {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void handle(this B b) => main_package.handle⁔(b);
}
partial class mainᴛC {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void handle(this C a) => main_package.handle⁔(a);
}
partial class mainᴛD {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void handle(this D b) => main_package.handle⁔(b);
}
// </MethodForwarders>
