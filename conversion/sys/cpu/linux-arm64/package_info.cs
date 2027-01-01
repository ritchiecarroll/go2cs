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
using static go.golang.org.x.sys.cpu_package;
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
[assembly: GoDynamicTypeLift("7374727563747b5f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061643b2048617341455320626f6f6c3b2048617341445820626f6f6c3b2048617341565820626f6f6c3b204861734156583220626f6f6c3b2048617341565835313220626f6f6c3b204861734156583531324620626f6f6c3b20486173415658353132434420626f6f6c3b20486173415658353132455220626f6f6c3b20486173415658353132504620626f6f6c3b20486173415658353132564c20626f6f6c3b20486173415658353132425720626f6f6c3b20486173415658353132445120626f6f6c3b2048617341565835313249464d4120626f6f6c3b2048617341565835313256424d4920626f6f6c3b2048617341565835313234564e4e495720626f6f6c3b2048617341565835313234464d41505320626f6f6c3b2048617341565835313256504f50434e54445120626f6f6c3b204861734156583531325650434c4d554c51445120626f6f6c3b20486173415658353132564e4e4920626f6f6c3b2048617341565835313247464e4920626f6f6c3b204861734156583531325641455320626f6f6c3b2048617341565835313256424d493220626f6f6c3b20486173415658353132424954414c4720626f6f6c3b204861734156583531324246313620626f6f6c3b20486173414d5854696c6520626f6f6c3b20486173414d58496e743820626f6f6c3b20486173414d584246313620626f6f6c3b20486173424d493120626f6f6c3b20486173424d493220626f6f6c3b204861734358313620626f6f6c3b2048617345524d5320626f6f6c3b204861734631364320626f6f6c3b20486173464d4120626f6f6c3b204861734c41484620626f6f6c3b204861734c5a434e5420626f6f6c3b204861734d4f56424520626f6f6c3b204861734f53585341564520626f6f6c3b2048617350434c4d554c51445120626f6f6c3b20486173504f50434e5420626f6f6c3b20486173524452414e4420626f6f6c3b2048617352445345454420626f6f6c3b204861735353453220626f6f6c3b204861735353453320626f6f6c3b20486173535353453320626f6f6c3b20486173535345343120626f6f6c3b20486173535345343220626f6f6c3b2048617341565849464d4120626f6f6c3b20486173415658564e4e4920626f6f6c3b20486173415658564e4e49496e743820626f6f6c3b204861735650434c4d554c51445120626f6f6c3b20486173585341564520626f6f6c3b205f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061647d", "X86ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061643b204861734441524e20626f6f6c3b2048617353435620626f6f6c3b204973504f5745523820626f6f6c3b204973504f5745523920626f6f6c3b204973504f574552313020626f6f6c3b205f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061647d", "PPC64ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061643b20486173465020626f6f6c3b204861734153494d4420626f6f6c3b204861734556545354524d20626f6f6c3b2048617341455320626f6f6c3b20486173504d554c4c20626f6f6c3b204861735348413120626f6f6c3b204861735348413220626f6f6c3b20486173435243333220626f6f6c3b2048617341544f4d49435320626f6f6c3b204861734650485020626f6f6c3b204861734153494d44485020626f6f6c3b20486173435055494420626f6f6c3b204861734153494d4452444d20626f6f6c3b204861734a5343565420626f6f6c3b2048617346434d4120626f6f6c3b204861734c5243504320626f6f6c3b204861734443504f5020626f6f6c3b204861735348413320626f6f6c3b20486173534d3320626f6f6c3b20486173534d3420626f6f6c3b204861734153494d44445020626f6f6c3b2048617353484135313220626f6f6c3b2048617353564520626f6f6c3b204861735356453220626f6f6c3b204861734153494d4446484d20626f6f6c3b2048617344495420626f6f6c3b2048617349384d4d20626f6f6c3b205f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061647d", "ARM64ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061643b20486173466173744d6973616c69676e656420626f6f6c3b204861734320626f6f6c3b204861735620626f6f6c3b204861735a626120626f6f6c3b204861735a626220626f6f6c3b204861735a627320626f6f6c3b204861735a626320626f6f6c3b204861735a76626220626f6f6c3b204861735a76626320626f6f6c3b204861735a766b6220626f6f6c3b204861735a766b7420626f6f6c3b204861735a766b6720626f6f6c3b204861735a766b6e20626f6f6c3b204861735a766b6e6320626f6f6c3b204861735a766b6e6720626f6f6c3b204861735a766b7320626f6f6c3b204861735a766b736320626f6f6c3b204861735a766b736720626f6f6c3b20564c454e422075696e743b205f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061647d", "RISCV64ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061643b204861734c535820626f6f6c3b204861734c41535820626f6f6c3b20486173435243333220626f6f6c3b204861734c414d43415320626f6f6c3b204861734c414d5f424820626f6f6c3b204861734c4c4143515f534352454c20626f6f6c3b2048617353435120626f6f6c3b20486173444241525f48494e545320626f6f6c3b205f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061647d", "Loong64ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061643b204861734d534120626f6f6c3b205f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061647d", "MIPS64Xᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061643b2048617353575020626f6f6c3b2048617348414c4620626f6f6c3b204861735448554d4220626f6f6c3b20486173323642495420626f6f6c3b20486173464153544d554c20626f6f6c3b2048617346504120626f6f6c3b2048617356465020626f6f6c3b204861734544535020626f6f6c3b204861734a41564120626f6f6c3b2048617349574d4d585420626f6f6c3b204861734352554e434820626f6f6c3b204861735448554d42454520626f6f6c3b204861734e454f4e20626f6f6c3b20486173564650763320626f6f6c3b20486173564650763344313620626f6f6c3b20486173544c5320626f6f6c3b20486173564650763420626f6f6c3b20486173494449564120626f6f6c3b20486173494449565420626f6f6c3b2048617356465044333220626f6f6c3b204861734c50414520626f6f6c3b204861734556545354524d20626f6f6c3b2048617341455320626f6f6c3b20486173504d554c4c20626f6f6c3b204861735348413120626f6f6c3b204861735348413220626f6f6c3b20486173435243333220626f6f6c3b205f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061647d", "ARMᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061643b204861735a4152434820626f6f6c3b204861735354464c4520626f6f6c3b204861734c4449535020626f6f6c3b2048617345494d4d20626f6f6c3b2048617344465020626f6f6c3b2048617345544633454820626f6f6c3b204861734d534120626f6f6c3b2048617341455320626f6f6c3b2048617341455343424320626f6f6c3b2048617341455343545220626f6f6c3b2048617341455347434d20626f6f6c3b20486173474841534820626f6f6c3b204861735348413120626f6f6c3b2048617353484132353620626f6f6c3b2048617353484135313220626f6f6c3b204861735348413320626f6f6c3b20486173565820626f6f6c3b2048617356584520626f6f6c3b205f20676f6c616e672e6f72672f782f7379732f6370752e43616368654c696e655061647d", "S390Xᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<bigEndian, byteOrder>]
[assembly: GoImplement<littleEndian, byteOrder>]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrays("wide")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/byteorder.go", "byteorder.cs", "ABQogoKmgoKogoKmgoKsggACFAACEKQ=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/cpu.go", "cpu.cs", "APABlASCgoKCggANJoKCgoKCgoKUlIKUgoKClKSClLS0graCgoKUpoKCgoK4xoKCpoKCpoKCpg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/cpu_arm64.go", "cpu_arm64.cs", "AAwcggAePoKClryCgqaClKaElLSCtpS2lLSCtpS2lLaUtpS2lLaUtpS4lLaUtpS2lLaUuJS0graUtIK2lJS2lNiClNiC")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/cpu_gc_arm64.go", "cpu_gc_arm64.cs", "AAgSoqKi")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/cpu_linux_arm64.go", "cpu_linux_arm64.cs", "ACdigoKCgoKClJSCpoIAAByClJSogoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCloKmgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/hwcap_linux.go", "hwcap_linux.cs", "ABI0hIKCkoKUtMamgoqUgoKClIKCtIKCtJS0xg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/parse.go", "parse.cs", "AAoi3JKCgpSClIKClIKClIKmgoKUgpSClII=", "23-41:1")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/proc_cpuinfo_linux.go", "proc_cpuinfo_linux.cs", "AA0ggoKClKSCgoKUgoKCgpSCgpSUgoKWlIKCpg==", "", "", "", "20:17")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/runtime_auxv.go", "runtime_auxv.cs", "AAoWgoKU")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/cpu/runtime_auxv_go121.go", "runtime_auxv_go121.cs", "AAoctII=")]
// </GoSourcePositionMaps>

namespace go.golang.org.x.sys;

using static go.golang.org.x.sys.cpu_package;

[GoPackage("cpu", ImportPath = "golang.org/x/sys/cpu")]
public static partial class cpu_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface byteOrder {}
    internal partial struct bigEndian {}
    internal partial struct littleEndian {}
    internal partial struct option {}
    [GoBoxViews] public partial struct ARM64ᴛ1 {}
    public partial struct ARMᴛ1 {}
    public partial struct CacheLinePad {}
    public partial struct Loong64ᴛ1 {}
    public partial struct MIPS64Xᴛ1 {}
    public partial struct PPC64ᴛ1 {}
    public partial struct RISCV64ᴛ1 {}
    public partial struct S390Xᴛ1 {}
    public partial struct X86ᴛ1 {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cpu_package.bigEndian)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cpuᴛbigEndian;
[GoMethodHost(typeof(cpu_package.littleEndian)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cpuᴛlittleEndian;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cpuᴛbigEndian {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint32 Uint32(this bigEndian _Δp0, slice<byte> b) => cpu_package.Uint32⁔(_Δp0, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint64 Uint64(this bigEndian _Δp0, slice<byte> b) => cpu_package.Uint64⁔(_Δp0, b);
}
partial class cpuᴛlittleEndian {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint32 Uint32(this littleEndian _Δp0, slice<byte> b) => cpu_package.Uint32⁔(_Δp0, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint64 Uint64(this littleEndian _Δp0, slice<byte> b) => cpu_package.Uint64⁔(_Δp0, b);
}
// </MethodForwarders>
