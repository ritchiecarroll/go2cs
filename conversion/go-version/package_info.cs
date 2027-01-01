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
using static go.github.com.hashicorp.go_version.version_package;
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
[assembly: GoImplement<Constraints, sort_package.Interface>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Constraint))]
[assembly: GoFieldAccess(typeof(go.github.com.hashicorp.go_version.version_package.Version))]
[assembly: GoFieldAccess(typeof(options))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/hashicorp/go-version@v1.9.0/constraint.go", "constraint.cs", "ABEmgoTMAAkYogALIoKCgoKCgqamqoKCpqiCgoK4AAIWgoKogoKCgoKWgoK4poKmgoKUgqamgqiCgoKmqIKqgqaCpoKCgqaCgqaCpLS0tLS0tLS2AAcQsqiqAAgOAAwmgqaCpqKmoqaipqKmtIKqgpiYgqyCgr6CqA==", "20-27:1")]
[assembly: GoPositionMap("github.com/hashicorp/go-version@v1.9.0/version.go", "version.cs", "ABcugoKUpoKClAALOoKCAAwkooKCgriCgoKUpoKClIKCrIKmgoKClIKCgoKCuKyCpoKCpgAIFoKCpgACEqSCqIKCgoKUgpSCpqaChIKCgoKagoaElIKGhJSUgoKCgoKWqKaigpSClIKCpqaCgoKmpoKCpoKCgoKmgoKCgqiCgpSmgoKUpoKCgoKCgoKmpoSCqIKUgpSCgqiCgoKmgoKmhIK4qoKCgriigqaogqiCqIKoggACEIIAAhKCAAIQgoKClAACEIKCggACFoKmgoKCgpSmgoKmgoKmqoKogqiCgoKmlKiCqIKUpLS6gg==", "24-26:1;31-33:1;64-66:1")]
[assembly: GoPositionMap("github.com/hashicorp/go-version@v1.9.0/version_collection.go", "version_collection.cs", "AAkUgqaCpoI=")]
// </GoSourcePositionMaps>

namespace go.github.com.hashicorp.go_version;

using static go.github.com.hashicorp.go_version.version_package;
using driver = go.database.sql.driver_package;

[GoPackage("version", ImportPath = "github.com/hashicorp/go-version")]
public static partial class version_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct @operator {}
    internal partial struct constraintOperation {}
    public partial struct Collection {}
    public partial struct Constraint {}
    public partial struct Constraints {}
    public partial struct Version {}
    public partial struct options {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsqlꓸdriver() => builtin.initPackage(typeof(database.sql.driver_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(version_package.Collection)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class versionᴛCollection;
[GoMethodHost(typeof(version_package.Constraint)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class versionᴛConstraint;
[GoMethodHost(typeof(version_package.Constraints)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class versionᴛConstraints;
[GoMethodHost(typeof(version_package.Version)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class versionᴛVersion;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class versionᴛCollection {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this Collection v) => version_package.Len⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this Collection v, nint i, nint j) => version_package.Less⁔(v, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Swap(this Collection v, nint i, nint j) => version_package.Swap⁔(v, i, j);
}
partial class versionᴛConstraint {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ΔEquals(this ref Constraint c, ж<Constraint> Ꮡcon) => version_package.ΔEquals⁔(ref c, Ꮡcon);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Check(this ref Constraint c, ж<Version> Ꮡv) => version_package.Check⁔(ref c, Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Prerelease(this ref Constraint c) => version_package.Prerelease⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Constraint c) => version_package.String⁔(ref c);
}
partial class versionᴛConstraints {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Check(this Constraints cs, ж<Version> Ꮡv) => version_package.Check⁔(cs, Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ΔEquals(this Constraints cs, Constraints c) => version_package.ΔEquals⁔(cs, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this Constraints cs) => version_package.Len⁔(cs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this Constraints cs, nint i, nint j) => version_package.Less⁔(cs, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Swap(this Constraints cs, nint i, nint j) => version_package.Swap⁔(cs, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Constraints cs) => version_package.String⁔(cs);
}
partial class versionᴛVersion {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Compare(this ref Version v, ж<Version> Ꮡother) => version_package.Compare⁔(ref v, Ꮡother);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool equalSegments(this ref Version v, ж<Version> Ꮡother) => version_package.equalSegments⁔(ref v, Ꮡother);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Version> Core(this ref Version v) => version_package.Core⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this ж<Version> Ꮡv, ж<Version> Ꮡo) => version_package.Equal⁔(Ꮡv, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool GreaterThan(this ref Version v, ж<Version> Ꮡo) => version_package.GreaterThan⁔(ref v, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool GreaterThanOrEqual(this ref Version v, ж<Version> Ꮡo) => version_package.GreaterThanOrEqual⁔(ref v, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool LessThan(this ref Version v, ж<Version> Ꮡo) => version_package.LessThan⁔(ref v, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool LessThanOrEqual(this ref Version v, ж<Version> Ꮡo) => version_package.LessThanOrEqual⁔(ref v, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Metadata(this ref Version v) => version_package.Metadata⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Prerelease(this ref Version v) => version_package.Prerelease⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<nint> Segments(this ref Version v) => version_package.Segments⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<int64> Segments64(this ref Version v) => version_package.Segments64⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Version v) => version_package.String⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> bytes(this ref Version v) => version_package.bytes⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Original(this ref Version v) => version_package.Original⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Prefix(this ref Version v) => version_package.Prefix⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ref Version v, slice<byte> b) => version_package.UnmarshalText⁔(ref v, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalText(this ref Version v) => version_package.MarshalText⁔(ref v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref Version v, any src) => version_package.Scan⁔(ref v, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this ref Version v) => version_package.Value⁔(ref v);
}
// </MethodForwarders>
