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
using encodecounter = go.@internal.coverage.encodecounter_package;
using io = go.io_package;
using pods = go.@internal.coverage.pods_package;
// </ImportedTypeAliases>

using go;
using static go.@internal.coverage.cfile_package;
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
[assembly: GoImplement<emitState, go.@internal.coverage.encodecounter_package.CounterVisitor>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.ReadSeeker>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("", Standard = true)]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(emitState))]
[assembly: GoFieldAccess(typeof(tstate))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/coverage/cfile/apis.go", "apis.cs", "ABEikoKUqJKClIKUgqiSgpSokoKUgqaCgpSCpoK4qJKCgpSCADt4goKUgoKmgoKmpg==")]
[assembly: GoPositionMap("internal/coverage/cfile/emit.go", "emit.cs", "ACRKAFOgAbKClIKCgoKmgoKmgoKCpoKCgsqCgpSCgpSmgoKClKzE7oKm7pSCkoKigoKUlIKCgsqCgqKClIKCgpSCgsqCpoKCgpSqooKClIKmlO6CuIKCpqyygpSCgoLMpIKUpoK4ggAHEICCpIK4gIKkgILagIK2qJKClAACEAAIBoKCgpSCgoKCpqzSgoKCgoKCgpQAAhwADQKCgpSCpoKCpoKCpqzSgIKkgILagIK2rLLmspSCooKUpoKUgoKClKaCgoKUgoK4goKCgsqCgoKCppSCpoKCgqYACBKCgoKCgoKUggAHEKaCgriUgqYAChDSgoKClIKCqsKCgpQAAhDSpoKClIKUgoKCgqKCgpSUgoI=", "455-461:1", "", "189=Getenv/1/1/2;264=Getenv/1/1/2;314=Getenv/1/1/4")]
[assembly: GoPositionMap("internal/coverage/cfile/hooks.go", "hooks.cs", "AAo4ABYIgoKU")]
[assembly: GoPositionMap("internal/coverage/cfile/testsupport.go", "testsupport.cs", "AB48woKCuILKgpSCAAcQgoKokoKCgoKClJKCgtwACBKCgoKClIK4goKCyoK4goKUgoK4AAkWxIKClJKUgoKClIKClIKCuKaSgoKUkoKCgpSCgoKClIK4gpSCpoKClLiCgsqCgoKCgoKUkoKCgoKCpoKCgqaClIKClLjuhqKCgpSCAAcQgoKClIKCgqYAAhLigpSmgoKCgoKUgqaClIKUgoKCpqaClA==", "69-74:1;138-140:1;159-193:2", "", "84=NewFormatter/1/1/2", "175:21", "75:59,76:13,147:56,148:9")]
// </GoSourcePositionMaps>

namespace go.@internal.coverage;

using static go.@internal.coverage.cfile_package;
using encodecounter = go.@internal.coverage.encodecounter_package;
using io = go.io_package;
using pods = go.@internal.coverage.pods_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("cfile")]
public static partial class cfile_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoBoxViews] internal partial struct emitState {}
    internal partial struct fileType {}
    internal partial struct pkfunc {}
    [GoBoxViews] internal partial struct tstate {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸhashꓸfnv() => builtin.initPackage(typeof(hash.fnv_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverage() => builtin.initPackage(typeof(go.@internal.coverage_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸcformat() => builtin.initPackage(typeof(go.@internal.coverage.cformat_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸcmerge() => builtin.initPackage(typeof(go.@internal.coverage.cmerge_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸdecodecounter() => builtin.initPackage(typeof(go.@internal.coverage.decodecounter_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸdecodemeta() => builtin.initPackage(typeof(go.@internal.coverage.decodemeta_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸencodecounter() => builtin.initPackage(typeof(go.@internal.coverage.encodecounter_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸencodemeta() => builtin.initPackage(typeof(go.@internal.coverage.encodemeta_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸcoverageꓸpods() => builtin.initPackage(typeof(go.@internal.coverage.pods_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(go.strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cfile_package.emitState)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cfileᴛemitState;
[GoMethodHost(typeof(cfile_package.tstate)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cfileᴛtstate;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cfileᴛemitState {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error emitCounterDataToWriter(this ж<emitState> Ꮡs, io.Writer w) => cfile_package.emitCounterDataToWriter⁔(Ꮡs, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error openMetaFile(this ref emitState s, /*[16]*/ array<byte> metaHash, uint64 metaLen) => cfile_package.openMetaFile⁔(ref s, metaHash, metaLen);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error openCounterFile(this ref emitState s, /*[16]*/ array<byte> metaHash) => cfile_package.openCounterFile⁔(ref s, metaHash);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error openOutputFiles(this ref emitState s, /*[16]*/ array<byte> metaHash, uint64 metaLen, fileType which) => cfile_package.openOutputFiles⁔(ref s, metaHash, metaLen, which);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error emitMetaDataFile(this ref emitState s, /*[16]*/ array<byte> finalHash, uint64 tlen) => cfile_package.emitMetaDataFile⁔(ref s, finalHash, tlen);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool needMetaDataFile(this ref emitState s) => cfile_package.needMetaDataFile⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error VisitFuncs(this ref emitState s, encodecounter.CounterVisitorFn f) => cfile_package.VisitFuncs⁔(ref s, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error emitCounterDataFile(this ж<emitState> Ꮡs, /*[16]*/ array<byte> finalHash, io.Writer w) => cfile_package.emitCounterDataFile⁔(Ꮡs, finalHash, w);
}
partial class cfileᴛtstate {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error processPod(this ж<tstate> Ꮡts, pods.Pod p, map<@string, EmptyStruct> importpaths) => cfile_package.processPod⁔(Ꮡts, p, importpaths);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error readAuxMetaFiles(this ж<tstate> Ꮡts, @string metafiles, map<@string, EmptyStruct> importpaths) => cfile_package.readAuxMetaFiles⁔(Ꮡts, metafiles, importpaths);
}
// </MethodForwarders>
