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
using static go.@internal.strconv_package;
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
[assembly: GoImplement<Error, error>]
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
[assembly: GoFieldAccess(typeof(@decimal))]
[assembly: GoFieldAccess(typeof(floatInfo))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/strconv/atob.go", "atob.cs", "AAcUspSklAAICJKClKqigpQ=")]
[assembly: GoPositionMap("internal/strconv/atoc.go", "atoc.cs", "AAc2ABQCgoK4gqamgoKClJSmgrjIgvyClKS4goKClJSCgpQ=")]
[assembly: GoPositionMap("internal/strconv/atof.go", "atof.cs", "AA4ksoKCgoKUgqYACBDSgpSCgqSClIKCpKaClIK2gqamooKCpoKUlLSCyIKCgqa0gpSCgraCgoKUgoKCgpSklIKUggAHEIKCgpSClLSCpIKUgoKUlIKmpoKmgq4ADAKmgpSUtILIgoKCgoKCgoKUgoKCgoKCgqSCtoKUgoK2goKClIKCgoKCgpS2goKCgoKUlKS0gpSCpoKCAAcQgoKClIKUtIKkgpSCgoKClIKmgpSmgqaCpoK4lMKCpoKCgtyClJSCgriCgoKClJSClIKCgpSUgrjKgoKCpoK4gqaCgoKCyoKUlISSgpSEkoKClLjKAAEWAAwCgpSCgpSm7IKClJSUpJSq0oKUgoKUlOyCgpSUlKSUAAIQ8oKCAAcQgoKUgpSCgtyCgriCgoKCgoKCgriClIKCgoKmgoKClIKU2sKCpoKCpoKCpqaCgqaCgoLKgoLMkoKUgoKClKbCgqaCgqaCgqamgoKmgoKCyoKCzJKClIKCgpQAAjwAGwKCgpSmgoKClA==")]
[assembly: GoPositionMap("internal/strconv/atofeisel.go", "atofeisel.cs", "ABYw+oKClJSCgriCgqamgoKCgpSClLiCgqaCuIKCgoLugpSCgpSmAA0WgoKUlIKCuIKCpqaCgoKClIKUuIKCpoK4goKCgu6ClIKClA==")]
[assembly: GoPositionMap("internal/strconv/atoi.go", "atoi.cs", "AAcWwgAWGoKUpKSklAALFrKUgqaUguyCgpSCtIK0grSC6qaCgoKqopS0tLaUgoKCgpSCtLS0poKmlJSUgpSUpoKmAAY4ABsClIK4gpS0griSgoKmgqaCgpSClIKClOiSlIKWgoKCgriCooKClJSClLiCrAAIDIKmgriCgoKCuJSCgqaCgpSCpoKmlA==")]
[assembly: GoPositionMap("internal/strconv/ctoa.go", "ctoa.cs", "AAcc8oKssoKUlIKCgpSCgoKUgg==")]
[assembly: GoPositionMap("internal/strconv/decimal.go", "decimal.cs", "ABUsgoKClIKmgoKUuIKCgoKCyIKCgsiCpKaCgpSssoKUgrqypoKCgoKCgriCgoKUggAHEpKClpKCgpSClIKClJSClJSmgoKCgoKCuIKCgoKCgoKUpoIAECQATJwBkoKClIKmqJKCgqaClpKCgoKCgoKCgpS4goKCgoKCgpSmgoKUgqiy2IKClLSCgpTKkoKUlIKUpq7igpSClLqygpSCqJKCuIKCgoKC3IKCqsKClIKCgpSClIKU")]
[assembly: GoPositionMap("internal/strconv/deps.go", "deps.cs", "AAkakIKCgpSCgoKUlKaU")]
[assembly: GoPositionMap("internal/strconv/ftoa.go", "ftoa.cs", "AB5EkgACNgAYAqqiAAoGgoKClIK0grS2goKClJaSlLS0pLiCyKSmgpSCpoK4goKClISSgpSUtLSkuILKgpTGtIKUxqSmgoKClKaokoKCgoKCgoKUlLS0yJS0tIKUpJSmgpSktoKCyoKUgoKClJSClLiq1IKCABAigpTcgoIAARDigoKClIKUgoLKAAEaAA4IuIKClIKCgpSCgpSCgtyUyurqyLiUgqSCpIIACRakgriCgpSmgoKCgoKClILKgoKClIKClJSmlLS0tqikgriCgoKCpriCgoKCgpS4qKSCuKamgoKUlKiSgriCgoK4goKCgoKUgpSCuIKCuIKUpoKCgoKClIKCgoLKgoKUgoKClJSmlLS0tg==")]
[assembly: GoPositionMap("internal/strconv/ftoadbox.go", "ftoadbox.cs", "AAcyABICgoKUpoKUgoKCgpSCgoKClIKCgoKUgqjegoKCgpSCgoKClIKCgoKCgoLKgoKCgoKCpqqilIKCgoKUgoKCgpSCgoKClIKo3oKCgoKUgoKCgpSCgoKCgoKCyoKCgoKCgqaqooKCgqiSlIKUgqiSqJKClIKUqJKokoKCgpSCgoKUlKiSgoKokoKCrOKCgoKs4oKCgqzigoKCrOKCgoKokqiSqrQABRLCgoKowoKCqJKokqjCgoKUgqiygoKUgg==")]
[assembly: GoPositionMap("internal/strconv/ftoafixed.go", "ftoafixed.cs", "AAoSAAQSABAagtyCggAWLoKClJQAESSUgpiiuAAKEtgACBCCgri4goKCgoLcgoKCgoLcgoKmAAgSgoKUgriCgpSCgg==")]
[assembly: GoPositionMap("internal/strconv/itoa.go", "itoa.cs", "AAoYsoKClIKClIKssoKClIKCgpSCgoKUlIKokqqigoKClKqigoKUgoKUggAFFgAJAoK4goKC3JSCgoKCgoKmgqaCgriCgqaCuIKCpoKClIKmggAMLJKClK7CAAISAAsMgoKCpoKCgoKUgtyCyoKCgoKClIKCgoKClA==")]
[assembly: GoPositionMap("internal/strconv/math.go", "math.cs", "ABEikoKo0oKCgqzygpQAAxDkAAIQ5KaCgpQAAkAAHQLcABhCAAgCAAsisoKCgqaCgoKUgIKCpICCgqSAgoKk")]
[assembly: GoPositionMap("internal/strconv/pow10tab.go", "pow10tab.cs", "AA8k")]
// </GoSourcePositionMaps>

namespace go.@internal;

using static go.@internal.strconv_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("strconv")]
public static partial class strconv_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct decimalSlice {}
    [GoBoxViews] internal partial struct floatInfo {}
    internal partial struct leftCheat {}
    internal partial struct uint128 {}
    [GoBoxViews] [GoValueClone("d")] public partial struct @decimal {}
    public partial struct Error {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(math.bits_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(strconv_package.Error)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class strconvᴛError;
[GoMethodHost(typeof(strconv_package.@decimal)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class strconvᴛdecimal;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class strconvᴛError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this Error e) => strconv_package.Error⁔(e);
}
partial class strconvᴛdecimal {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*ok*/ set(this ref @decimal b, @string s) => strconv_package.set⁔(ref b, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (uint64 b, bool overflow) floatBits(this ж<@decimal> Ꮡd, ж<floatInfo> Ꮡflt) => strconv_package.floatBits⁔(Ꮡd, Ꮡflt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref @decimal a) => strconv_package.String⁔(ref a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Assign(this ж<@decimal> Ꮡa, uint64 v) => strconv_package.Assign⁔(Ꮡa, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Shift(this ж<@decimal> Ꮡa, nint k) => strconv_package.Shift⁔(Ꮡa, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Round(this ж<@decimal> Ꮡa, nint nd) => strconv_package.Round⁔(Ꮡa, nd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void RoundDown(this ж<@decimal> Ꮡa, nint nd) => strconv_package.RoundDown⁔(Ꮡa, nd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void RoundUp(this ref @decimal a, nint nd) => strconv_package.RoundUp⁔(ref a, nd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 RoundedInteger(this ж<@decimal> Ꮡa) => strconv_package.RoundedInteger⁔(Ꮡa);
}
// </MethodForwarders>
