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
global using gojqꓸModuleLoader = object;
using gojq = go.github.com.itchyny.gojq_package;
using io = go.io_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.itchyny.gojq.cli_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b45786974436f6465282920696e747d", "run_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b466428292075696e747074727d", "runInternal_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4a534f4e50617273654572726f7228292028737472696e672c20737472696e672c206572726f72297d", "runInternal_typeᴛ2")]
[assembly: GoDynamicTypeLift("696e746572666163657b517565727950617273654572726f7228292028737472696e672c20737472696e672c206572726f72297d", "runInternal_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b6973456d7074794572726f7228297d", "run_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<compileError, error>(Pointer = true)]
[assembly: GoImplement<emptyError, error>(Pointer = true)]
[assembly: GoImplement<encoder, marshaler>(Pointer = true)]
[assembly: GoImplement<exitCodeError, error>(Pointer = true)]
[assembly: GoImplement<filesInputIter, inputIter>(Pointer = true)]
[assembly: GoImplement<flagParseError, error>(Pointer = true)]
[assembly: GoImplement<go.github.com.itchyny.gojq_package.HaltError, error>(Pointer = true)]
[assembly: GoImplement<inputReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<inputReader, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<jsonInputIter, inputIter>(Pointer = true)]
[assembly: GoImplement<jsonParseError, error>(Pointer = true)]
[assembly: GoImplement<nullInputIter, inputIter>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<queryParseError, error>(Pointer = true)]
[assembly: GoImplement<rawInputIter, inputIter>(Pointer = true)]
[assembly: GoImplement<rawMarshaler, marshaler>(Pointer = true)]
[assembly: GoImplement<readAllIter, inputIter>(Pointer = true)]
[assembly: GoImplement<slurpInputIter, inputIter>(Pointer = true)]
[assembly: GoImplement<slurpRawInputIter, inputIter>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<yamlInputIter, inputIter>(Pointer = true)]
[assembly: GoImplement<yamlMarshaler, marshaler>(Pointer = true)]
[assembly: GoImplement<yamlParseError, error>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.encoding.json_package.SyntaxError))]
[assembly: GoFieldAccess(typeof(go.github.com.itchyny.go_yaml.yaml_package.ParserError))]
[assembly: GoFieldAccess(typeof(go.github.com.itchyny.go_yaml.yaml_package.TypeError))]
[assembly: GoFieldAccess(typeof(go.github.com.itchyny.go_yaml.yaml_package.UnmarshalError))]
[assembly: GoFieldAccess(typeof(go.github.com.itchyny.gojq_package.ParseError))]
[assembly: GoFieldAccess(typeof(inputReader))]
[assembly: GoFieldAccess(typeof(jsonInputIter))]
[assembly: GoFieldAccess(typeof(stringScanner))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/cli.go", "cli.cs", "AFesAaKCgpSClJQADgaygoKClIIADhiSlIKSlIiAkoKCgpSClIKCgriAgoKCgraClISCgpSCgoKUgpSCgoKUgpSCgoKUgpSCgpSCgoKCgpSClLiCuJKCgpSCgpSCgpSUgoKCgriCgpSCgpSCggAIEJKClLyChqKUhqKUlIKUpoKWgoKClKaigpSClMa0tLSCgoKUuIKUpoKCgoKClICCgoKkgIKCgoKUgoKmgpSCtoKUpoKCgoKClICCpIKUlICCpIKClKaCgoKCuKaCgpSCgoKCgoKUgoKU1oKAhKSAgqSmgoSU", "129-129:1;225-229:2;248-255:3;249-254:3.1;309-315:1", "", "125=Version/1/1/11;266=NewModuleLoader/1/1/1,WithModuleLoader/1/1/1,WithEnvironLoader/1/1/2,WithVariables/1/1/3,WithFunction/1/3/4,WithFunction/2/3/5,Invoke/1/1/14,WithFunction/3/3/6,WithInputIter/1/1/16;306=newFilesInputIter/1/1/1;461=marshal/1/1/1;474=marshal/1/1/1", "", "150:60,151:9,250:58,251:13,343:62,344:13")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/color.go", "color.cs", "AAoWgqaigrqCkpKSkpKSkqaCgoKCgoKUpqaCgriCgoKUlKY=")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/encoder.go", "encoder.cs", "ABsyhKaCkoKmgoKmgpS0gpTGtLS0tLSAgtaAguakgpSogoKClIKCgpSChIKCpqiCgpSCgoKCgoKUgpSUtLS0tLS0tIKCgrSCgpSCgoKUgoKClJSClIKCuIKCgoKClIKUgqaCgpSC9oKCgoqCgoKUloKClIKUgoKClIKmgoKUgqaCgoKClMqCgpSCgoKU6oKClIKCuIKClIKC", "197-199:1")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/error.go", "error.cs", "ABgsgqaUgoKU7oKmlILugqaC7oKmggAHEIKCgoKUgoK2uIIACBKCgoKCgpSCgrYACBKCgoKCgoKCgoKCgpK4gsjCgoKCgoKUgoKCgqaCgoKClIKClJSCpoKCgoKCgpSmpoKCAAcQwoKUgoKCgoKUgoKUgqiCqqKClIKU", "", "", "89=formatLineInfo/1/1/1;116=formatLineInfo/1/1/1;147=formatLineInfo/1/1/1;235=IndexByte/2/2/1")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/flags.go", "flags.cs", "AAkUgoKCgoKCgoKAgoKCtoCCtoKCgoKCqsiCtIKCgoKUgoKmgtiCgoKCgpSCgqaCgsaCgpSUlIKUtIKUtIKClIKClILGgoKCppSClMaClIKUgoKC1oKCgoKUgoKUlIKUlIKmpoKCgoKCgoKClIKCgIKCgpSkgoCCgpSUgqSAgoKkgoKU")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/inputs.go", "inputs.cs", "ABYsgoKCpoKmwoKUgIKkgoKCgpSCooKCpoKClJSCABIkgoKCgrCAkqaigpSCgoKClIKCgoKCgpKmkpSCkqKUpoKCpoKmgoKCgu6CpoKClIKmgoKmggALGIamgoKUgoKCgoKClJSCgoKUgoKUlIKUlICCpICCpLiCgoKUgpSmgoKUAAgSgqaCgpSCgoKClIKmpoKCpoIACRSCgoKmgoKUgoKCgpSSlKaCgqaCAAcQgqaCgpSCgoKCgoKClIKUuIKCgoKUpoIACBKCpoKClIKCgpSmgoKmggAHEIKmooKUgoKCgoKCgpSClLiCgoKClKaC", "81-81:1", "", "50=LimitReader/1/1/1")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/marshaler.go", "marshaler.cs", "ABMogoKClIKUpoLugoKClJSClA==")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/run.go", "run.cs", "7II=", "", "", "8=run/1/1/4")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/cli/stream.go", "stream.cs", "AA4cggANIIKkgqSkgpS0xoKCgoKUlIKUlLS0goKUxoKCgpSCpIKClIK2pIKkpIKkgqSC7IKCgg==")]
// </GoSourcePositionMaps>

namespace go.github.com.itchyny.gojq;

using static go.github.com.itchyny.gojq.cli_package;
using gojq = go.github.com.itchyny.gojq_package;
using io = go.io_package;

[GoPackage("cli", ImportPath = "github.com/itchyny/gojq/cli")]
public static partial class cli_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface inputIter {}
    internal partial interface marshaler {}
    internal partial interface runInternal_type {}
    internal partial interface runInternal_typeᴛ1 {}
    internal partial interface runInternal_typeᴛ2 {}
    internal partial interface run_type {}
    internal partial interface run_typeᴛ1 {}
    internal partial struct cli {}
    internal partial struct compileError {}
    internal partial struct emptyError {}
    [GoLocalName("keyVal")] internal partial struct encodeObject_keyVal {}
    [GoValueClone("buf")] internal partial struct encoder {}
    internal partial struct exitCodeError {}
    internal partial struct filesInputIter {}
    internal partial struct flagParseError {}
    internal partial struct flagopts {}
    internal partial struct inputReader {}
    [GoBoxViews] internal partial struct jsonInputIter {}
    internal partial struct jsonParseError {}
    internal partial struct jsonStream {}
    internal partial struct nullInputIter {}
    internal partial struct queryParseError {}
    internal partial struct rawInputIter {}
    internal partial struct rawMarshaler {}
    internal partial struct readAllIter {}
    internal partial struct slurpInputIter {}
    internal partial struct slurpRawInputIter {}
    internal partial struct stringScanner {}
    internal partial struct yamlInputIter {}
    internal partial struct yamlMarshaler {}
    internal partial struct yamlParseError {}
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
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸitchynyꓸgo_yaml() => builtin.initPackage(typeof(go.github.com.itchyny.go_yaml.yaml_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸitchynyꓸgojq() => builtin.initPackage(typeof(go.github.com.itchyny.gojq_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸmattnꓸgo_isatty() => builtin.initPackage(typeof(go.github.com.mattn.go_isatty.isatty_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸmattnꓸgo_runewidth() => builtin.initPackage(typeof(go.github.com.mattn.go_runewidth.runewidth_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cli_package.cli)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛcli;
[GoMethodHost(typeof(cli_package.compileError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛcompileError;
[GoMethodHost(typeof(cli_package.emptyError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛemptyError;
[GoMethodHost(typeof(cli_package.encoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛencoder;
[GoMethodHost(typeof(cli_package.exitCodeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛexitCodeError;
[GoMethodHost(typeof(cli_package.filesInputIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛfilesInputIter;
[GoMethodHost(typeof(cli_package.flagParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛflagParseError;
[GoMethodHost(typeof(cli_package.inputReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛinputReader;
[GoMethodHost(typeof(cli_package.jsonInputIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛjsonInputIter;
[GoMethodHost(typeof(cli_package.jsonParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛjsonParseError;
[GoMethodHost(typeof(cli_package.jsonStream)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛjsonStream;
[GoMethodHost(typeof(cli_package.nullInputIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛnullInputIter;
[GoMethodHost(typeof(cli_package.queryParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛqueryParseError;
[GoMethodHost(typeof(cli_package.rawInputIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛrawInputIter;
[GoMethodHost(typeof(cli_package.rawMarshaler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛrawMarshaler;
[GoMethodHost(typeof(cli_package.readAllIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛreadAllIter;
[GoMethodHost(typeof(cli_package.slurpInputIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛslurpInputIter;
[GoMethodHost(typeof(cli_package.slurpRawInputIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛslurpRawInputIter;
[GoMethodHost(typeof(cli_package.stringScanner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛstringScanner;
[GoMethodHost(typeof(cli_package.yamlInputIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛyamlInputIter;
[GoMethodHost(typeof(cli_package.yamlMarshaler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛyamlMarshaler;
[GoMethodHost(typeof(cli_package.yamlParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cliᴛyamlParseError;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cliᴛcli {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint run(this ж<cli> Ꮡcli, slice<@string> args) => cli_package.run⁔(Ꮡcli, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ runInternal(this ж<cli> Ꮡcli, slice<@string> args) => cli_package.runInternal⁔(Ꮡcli, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static inputIter /*iter*/ createInputIter(this ж<cli> Ꮡcli, slice<@string> args) => cli_package.createInputIter⁔(Ꮡcli, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error process(this ref cli cli, inputIter iter, ж<gojq.Code> Ꮡcode) => cli_package.process⁔(ref cli, iter, Ꮡcode);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error printValues(this ref cli cli, gojq.Iter iter) => cli_package.printValues⁔(ref cli, iter);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static marshaler createMarshaler(this ref cli cli) => cli_package.createMarshaler⁔(ref cli);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static any funcDebug(this ref cli cli, any v, slice<any> _Δp2) => cli_package.funcDebug⁔(ref cli, v, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any funcStderr(this ref cli cli, any v, slice<any> _) => cli_package.funcStderr⁔(ref cli, v, _);
}
partial class cliᴛcompileError {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref compileError err) => cli_package.Error⁔(ref err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint ExitCode(this ref compileError _) => cli_package.ExitCode⁔(ref _);
}
partial class cliᴛemptyError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref emptyError _) => cli_package.Error⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void isEmptyError(this ref emptyError _) => cli_package.isEmptyError⁔(ref _);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint ExitCode(this ref emptyError err) => cli_package.ExitCode⁔(ref err);
}
partial class cliᴛencoder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error flush(this ref encoder e) => cli_package.flush⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error marshal(this ref encoder e, any v, io.Writer w) => cli_package.marshal⁔(ref e, v, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error encode(this ref encoder e, any v) => cli_package.encode⁔(ref e, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void encodeFloat64(this ref encoder e, float64 f) => cli_package.encodeFloat64⁔(ref e, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void encodeString(this ref encoder e, @string s, slice<byte> color) => cli_package.encodeString⁔(ref e, s, color);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error encodeArray(this ref encoder e, slice<any> vs) => cli_package.encodeArray⁔(ref e, vs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error encodeObject(this ref encoder e, map<@string, any> vs) => cli_package.encodeObject⁔(ref e, vs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeIndent(this ref encoder e) => cli_package.writeIndent⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeIndentInternal(this ref encoder e, nint n, @string spaces) => cli_package.writeIndentInternal⁔(ref e, n, spaces);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeByte(this ref encoder e, byte b, slice<byte> color) => cli_package.writeByte⁔(ref e, b, color);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void write(this ref encoder e, slice<byte> bs, slice<byte> color) => cli_package.write⁔(ref e, bs, color);
}
partial class cliᴛexitCodeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref exitCodeError err) => cli_package.Error⁔(ref err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void isEmptyError(this ref exitCodeError _) => cli_package.isEmptyError⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint ExitCode(this ref exitCodeError err) => cli_package.ExitCode⁔(ref err);
}
partial class cliᴛfilesInputIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref filesInputIter i) => cli_package.Next⁔(ref i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this ref filesInputIter i) => cli_package.Close⁔(ref i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Name(this ref filesInputIter i) => cli_package.Name⁔(ref i);
}
partial class cliᴛflagParseError {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref flagParseError err) => cli_package.Error⁔(ref err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint ExitCode(this ref flagParseError _) => cli_package.ExitCode⁔(ref _);
}
partial class cliᴛinputReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string getContents(this ж<inputReader> Ꮡir, ж<int64> Ꮡoffset, ж<nint> Ꮡline) => cli_package.getContents⁔(Ꮡir, Ꮡoffset, Ꮡline);
}
partial class cliᴛjsonInputIter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (any, bool) Next(this ж<jsonInputIter> Ꮡi) => cli_package.Next⁔(Ꮡi);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref jsonInputIter i) => cli_package.Close⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref jsonInputIter i) => cli_package.Name⁔(ref i);
}
partial class cliᴛjsonParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref jsonParseError err) => cli_package.Error⁔(ref err);
}
partial class cliᴛjsonStream {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, error) next(this ref jsonStream s) => cli_package.next⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> copyPath(this ref jsonStream s) => cli_package.copyPath⁔(ref s);
}
partial class cliᴛnullInputIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref nullInputIter i) => cli_package.Next⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref nullInputIter i) => cli_package.Close⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref nullInputIter _) => cli_package.Name⁔(ref _);
}
partial class cliᴛqueryParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref queryParseError err) => cli_package.Error⁔(ref err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint ExitCode(this ref queryParseError _) => cli_package.ExitCode⁔(ref _);
}
partial class cliᴛrawInputIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref rawInputIter i) => cli_package.Next⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref rawInputIter i) => cli_package.Close⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref rawInputIter i) => cli_package.Name⁔(ref i);
}
partial class cliᴛrawMarshaler {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error marshal(this ref rawMarshaler m, any v, io.Writer w) => cli_package.marshal⁔(ref m, v, w);
}
partial class cliᴛreadAllIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref readAllIter i) => cli_package.Next⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref readAllIter i) => cli_package.Close⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref readAllIter i) => cli_package.Name⁔(ref i);
}
partial class cliᴛslurpInputIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref slurpInputIter i) => cli_package.Next⁔(ref i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this ref slurpInputIter i) => cli_package.Close⁔(ref i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Name(this ref slurpInputIter i) => cli_package.Name⁔(ref i);
}
partial class cliᴛslurpRawInputIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref slurpRawInputIter i) => cli_package.Next⁔(ref i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this ref slurpRawInputIter i) => cli_package.Close⁔(ref i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Name(this ref slurpRawInputIter i) => cli_package.Name⁔(ref i);
}
partial class cliᴛstringScanner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string line, nint start, bool ok) next(this ref stringScanner ss) => cli_package.next⁔(ref ss);
}
partial class cliᴛyamlInputIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref yamlInputIter i) => cli_package.Next⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref yamlInputIter i) => cli_package.Close⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref yamlInputIter i) => cli_package.Name⁔(ref i);
}
partial class cliᴛyamlMarshaler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error marshal(this ref yamlMarshaler m, any v, io.Writer w) => cli_package.marshal⁔(ref m, v, w);
}
partial class cliᴛyamlParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref yamlParseError err) => cli_package.Error⁔(ref err);
}
// </MethodForwarders>
