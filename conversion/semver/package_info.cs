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
global using driverꓸValue = object;
using driver = go.database.sql.driver_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.Masterminds.semver.v3.semver_package;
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
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(constraint))]
[assembly: GoFieldAccess(typeof(go.github.com.Masterminds.semver.v3.semver_package.Version))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/Masterminds/semver/v3@v3.5.0/collection.go", "collection.cs", "AAYUgqqCqoI=")]
[assembly: GoPositionMap("github.com/Masterminds/semver/v3@v3.5.0/constraints.go", "constraints.cs", "ABRCmJikgqiUgoKUgoKChIKmgoKUgoKCgqyCppSmuKiIgoKCgoK4griqpJiCgoKGgoKCgpSYgoLKgrimgoKUgoKCgpaCpqaogoKCppSoggAMIoIADh6UyrgABBAAEDaiqILKgoKCgqbKgoKCgoKCgoKCgoKCgoKmgoimgoKClKqCiKYABxCopoKmgoKUgoKCgoKChIKCgpSUuIKCpqaogqaUgoKClKaCgoKChoKGgoKUqoKClKamgqaCgpSmqIKmgoKUpqaCppSCgoKUpoKCgqYAAhKmgqaCqoSmgqaCpqqmgqaCpoKCpgACGKaCqIKmloqCgpSogpaCgoKUloKqgoKUpoKUpMiCgoKUgoKCpg==")]
[assembly: GoPositionMap("github.com/Masterminds/semver/v3@v3.5.0/version.go", "version.cs", "ABpEhoiIhoaIAA44goIABRqIgqaCqIKCprqCgoKCgrqCgoKCgryCgqaCuoKCgqaCgqaCgqaugoKUgpSChoKqgoKUgoKUptyCgoKmgoKCpqaCgoKmrIKCuIKCuKaCgoKm3IKCgqaCgoKmpoKCgqasgoK4goK4roIACBKWqIKCgpQAAhCClIKClIKmqIKogqiCqIKogqiCqISClAACEIKKgoKUgoKClJSCAAIQgoKCgoKClIKCAAISgoKCgoKCgpSCgqqCgoKCpoKCqoKCgoKmgoKogqiCqIKogqyCgpSClAACFKaAgqSAgqSAgriClIKUgpSCpqiCgoKUgoKUgoKCgoKCqIKogoKCppSogqiCgpS0tLSUgoKUgoKCgoKCqIKmgoKUgqamhoKYgpSCgqiGgoKmgoKmgoK+poSCqoKClKaCgpQAAhSCloKClIKEgoSWgpSoggACEoKCgoKCgoKUgriugoKCgoKCpqiCgoKCgpSCgriCgoKUgoK4goKClIKCuIKCuIKCuA==", "734-736:1")]
// </GoSourcePositionMaps>

namespace go.github.com.Masterminds.semver.v3;

using static go.github.com.Masterminds.semver.v3.semver_package;
using driver = go.database.sql.driver_package;

[GoPackage("semver", ImportPath = "github.com/Masterminds/semver/v3")]
public static partial class semver_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct constraint {}
    public partial struct Collection {}
    public partial struct Constraints {}
    public partial struct Version {}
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
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsqlꓸdriver() => builtin.initPackage(typeof(database.sql.driver_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(semver_package.Collection)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class semverᴛCollection;
[GoMethodHost(typeof(semver_package.Constraints)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class semverᴛConstraints;
[GoMethodHost(typeof(semver_package.Version)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class semverᴛVersion;
[GoMethodHost(typeof(semver_package.constraint)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class semverᴛconstraint;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class semverᴛCollection {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this Collection c) => semver_package.Len⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this Collection c, nint i, nint j) => semver_package.Less⁔(c, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Swap(this Collection c, nint i, nint j) => semver_package.Swap⁔(c, i, j);
}
partial class semverᴛConstraints {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Check(this Constraints cs, ж<Version> Ꮡv) => semver_package.Check⁔(cs, Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool, slice<error>) Validate(this Constraints cs, ж<Version> Ꮡv) => semver_package.Validate⁔(cs, Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Constraints cs) => semver_package.String⁔(cs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ref Constraints cs, slice<byte> text) => semver_package.UnmarshalText⁔(ref cs, text);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalText(this Constraints cs) => semver_package.MarshalText⁔(cs);
}
partial class semverᴛVersion {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Version v) => semver_package.String⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Original(this ref Version v) => semver_package.Original⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Major(this Version v) => semver_package.Major⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Minor(this Version v) => semver_package.Minor⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Patch(this Version v) => semver_package.Patch⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Prerelease(this Version v) => semver_package.Prerelease⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Metadata(this Version v) => semver_package.Metadata⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string originalVPrefix(this Version v) => semver_package.originalVPrefix⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Version IncPatch(this Version v) => semver_package.IncPatch⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Version IncMinor(this Version v) => semver_package.IncMinor⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Version IncMajor(this Version v) => semver_package.IncMajor⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (Version, error) SetPrerelease(this Version v, @string prerelease) => semver_package.SetPrerelease⁔(v, prerelease);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (Version, error) SetMetadata(this Version v, @string metadata) => semver_package.SetMetadata⁔(v, metadata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool LessThan(this ж<Version> Ꮡv, ж<Version> Ꮡo) => semver_package.LessThan⁔(Ꮡv, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool LessThanEqual(this ж<Version> Ꮡv, ж<Version> Ꮡo) => semver_package.LessThanEqual⁔(Ꮡv, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool GreaterThan(this ж<Version> Ꮡv, ж<Version> Ꮡo) => semver_package.GreaterThan⁔(Ꮡv, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool GreaterThanEqual(this ж<Version> Ꮡv, ж<Version> Ꮡo) => semver_package.GreaterThanEqual⁔(Ꮡv, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this ж<Version> Ꮡv, ж<Version> Ꮡo) => semver_package.Equal⁔(Ꮡv, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Compare(this ж<Version> Ꮡv, ж<Version> Ꮡo) => semver_package.Compare⁔(Ꮡv, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalJSON(this ref Version v, slice<byte> b) => semver_package.UnmarshalJSON⁔(ref v, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalJSON(this Version v) => semver_package.MarshalJSON⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ref Version v, slice<byte> text) => semver_package.UnmarshalText⁔(ref v, text);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalText(this Version v) => semver_package.MarshalText⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref Version v, any value) => semver_package.Scan⁔(ref v, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this Version v) => semver_package.Value⁔(v);
}
partial class semverᴛconstraint {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (bool, error) check(this ж<constraint> Ꮡc, ж<Version> Ꮡv, bool includePre) => semver_package.check⁔(Ꮡc, Ꮡv, includePre);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @string(this ref constraint c) => semver_package.string⁔(ref c);
}
// </MethodForwarders>
