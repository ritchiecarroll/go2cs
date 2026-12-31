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
using context = go.context_package;
using fs = go.io.fs_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.BurntSushi.toml.@internal.toml_test.tomltest_package;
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
[assembly: GoImplement<CommandParser, Parser>(Pointer = true)]
[assembly: GoImplement<CommandParser, Parser>]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<embed_package.FS, go.io.fs_package.FS>]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<timeoutError, error>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("github.com/BurntSushi/toml")]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.ExitError))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/internal/toml-test/json.go", "json.cs", "AAgigpSktLiCgoKogpSClIKmloKCgqaCgoK6goKmpoKCgqaCgriCqoKCpqaCgoKmgoKmgqaCqIKogoK2goKolKSkgpTIgoKqpoSCgpKCqqaCgqaCgqaCqqbK7oKCgqaCgqaCgpSCqqaCgpSUpoKClIKUgpSmgryC", "", "", "70=fmtType/1/1/1;230=fmtHashV/1/1/3,fmtType/1/1/3;235=fmtHashV/1/2/3,fmtHashV/2/2/3")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/internal/toml-test/runner.go", "runner.cs", "ACJIgoKClAAylgGCqKKClIKCgpSCuJiCgoKUpoKAgraCgIK2AAISooKClIKUgpSClIKigpSUlAAIEoKC3IKCgoKCgqaCgpKQgKSUgoKUlIKCgpSmgpSmgpSUmoKCgpSkqISAgraSgpSCpoKCgriCuqKCgqaCgpSCgoKCgriogoKCgqaCgqaUlKaCgoKmpqKCgoKUgoKCgoK4gpSUgoKogoKUpoKCgoKmgpSClJSClIKUgpSmooKCgraClIKUlIKUgqSClISCuoKCgqSChJSogoK2goKmqLKCgoKUprKCpoKCgpSmwoKCgqaClJTCgoKClIKClKiCgpSmooKUoqY=", "217-243:1;218-218:1.1;247-250:2;269-286:1", "", "107=Join/1/1/1", "363:17,393:17", "196:56,197:17")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/internal/toml-test/toml.go", "toml.cs", "AAwqgoKCvIKqppSkgoKUpLS4goKCppaCgoKmgoKCuoKCpqaKgoKCgqaCgriCqoKCpqiCgpS0pJS0pIKqgoK4poK0pKiClIKUtLiigoKUgg==", "", "", "16=fmtVal/1/2/3,fmtType/1/2/3,fmtVal/2/2/3,fmtType/2/2/3;21=fmtVal/1/2/3,fmtType/1/2/3,fmtVal/2/2/3,fmtType/2/2/3")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/internal/toml-test/version.go", "version.cs", "AAkQ")]
// </GoSourcePositionMaps>

namespace go.github.com.BurntSushi.toml.@internal.toml_test;

using static go.github.com.BurntSushi.toml.@internal.toml_test.tomltest_package;
using context = go.context_package;
using fs = go.io.fs_package;
using ꓸꓸꓸany = variadic<any>;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("tomltest", ImportPath = "github.com/BurntSushi/toml/internal/toml-test")]
public static partial class tomltest_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct timeoutError {}
    internal partial struct versionSpec {}
    public partial interface Parser {}
    public partial struct CommandParser {}
    public partial struct Runner {}
    public partial struct Test {}
    public partial struct Tests {}
    public partial struct testType {}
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
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸembed() => builtin.initPackage(typeof(embed_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸBurntSushiꓸtoml() => builtin.initPackage(typeof(go.github.com.BurntSushi.toml_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸpath() => builtin.initPackage(typeof(path_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(go.path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(tomltest_package.CommandParser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomltestᴛCommandParser;
[GoMethodHost(typeof(tomltest_package.Runner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomltestᴛRunner;
[GoMethodHost(typeof(tomltest_package.Test)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomltestᴛTest;
[GoMethodHost(typeof(tomltest_package.timeoutError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomltestᴛtimeoutError;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class tomltestᴛCommandParser {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string output, bool outputIsError, error err) Encode(this CommandParser c, context.Context ctx, @string input) => tomltest_package.Encode⁔(c, ctx, input);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, bool, error) Decode(this CommandParser c, context.Context ctx, @string input) => tomltest_package.Decode⁔(c, ctx, input);
}
partial class tomltestᴛRunner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) List(this Runner r) => tomltest_package.List⁔(r);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (Tests, error) Run(this Runner rʗp) => tomltest_package.Run⁔(rʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error findTOML(this Runner r, @string path, ж<slice<@string>> ᏑappendTo, slice<@string> exclude) => tomltest_package.findTOML⁔(r, path, ᏑappendTo, exclude);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) findTests(this ж<Runner> Ꮡr) => tomltest_package.findTests⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool hasSkip(this Runner r, @string path) => tomltest_package.hasSkip⁔(r, path);
}
partial class tomltestᴛTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Test CompareJSON(this Test r, any want, any have) => tomltest_package.CompareJSON⁔(r, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test cmpJSONMaps(this Test r, map<@string, any> want, any have) => tomltest_package.cmpJSONMaps⁔(r, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test cmpJSONArrays(this Test r, any want, any have) => tomltest_package.cmpJSONArrays⁔(r, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test cmpJSONValues(this Test r, map<@string, any> want, map<@string, any> have) => tomltest_package.cmpJSONValues⁔(r, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test cmpAsStrings(this Test r, @string want, @string have) => tomltest_package.cmpAsStrings⁔(r, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test cmpFloats(this Test r, @string want, @string have) => tomltest_package.cmpFloats⁔(r, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test cmpAsDatetimes(this Test r, @string kind, @string want, @string have) => tomltest_package.cmpAsDatetimes⁔(r, kind, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test kjoin(this Test r, @string key) => tomltest_package.kjoin⁔(r, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test mismatch(this Test r, @string wantType, any want, any have) => tomltest_package.mismatch⁔(r, wantType, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test valMismatch(this Test r, @string wantType, @string haveType, any want, any have) => tomltest_package.valMismatch⁔(r, wantType, haveType, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Test Run(this Test t, Parser p, fs.FS fsys) => tomltest_package.Run⁔(t, p, fsys);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test runInvalid(this Test t, Parser p, fs.FS fsys) => tomltest_package.runInvalid⁔(t, p, fsys);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test runValid(this Test tʗp, Parser p, fs.FS fsys) => tomltest_package.runValid⁔(tʗp, p, fsys);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string path, @string data, error err) ReadInput(this Test t, fs.FS fsys) => tomltest_package.ReadInput⁔(t, fsys);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string path, @string data, error err) ReadWant(this Test t, fs.FS fsys) => tomltest_package.ReadWant⁔(t, fsys);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any v, error err) ReadWantJSON(this ж<Test> Ꮡt, fs.FS fsys) => tomltest_package.ReadWantJSON⁔(Ꮡt, fsys);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any v, error err) ReadWantTOML(this ж<Test> Ꮡt, fs.FS fsys) => tomltest_package.ReadWantTOML⁔(Ꮡt, fsys);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static testType Type(this Test t) => tomltest_package.Type⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test fail(this Test t, @string format, params ꓸꓸꓸany vʗp) => tomltest_package.fail⁔(t, format, vʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test bug(this Test t, @string format, params ꓸꓸꓸany vʗp) => tomltest_package.bug⁔(t, format, vʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Failed(this Test t) => tomltest_package.Failed⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Test CompareTOML(this Test r, any want, any have) => tomltest_package.CompareTOML⁔(r, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test cmpTOMLMap(this Test r, map<@string, any> want, any have) => tomltest_package.cmpTOMLMap⁔(r, want, have);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Test cmpTOMLArrays(this Test r, slice<any> want, any have) => tomltest_package.cmpTOMLArrays⁔(r, want, have);
}
partial class tomltestᴛtimeoutError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this timeoutError err) => tomltest_package.Error⁔(err);
}
// </MethodForwarders>
