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
using fmt = go.fmt_package;
using io = go.io_package;
using reflect = go.reflect_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.stretchr.testify.@internal.spew_package;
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
[assembly: GoImplement<fmt_package.State, io_package.Writer>]
[assembly: GoImplement<formatState, fmt_package.Formatter>(Pointer = true)]
[assembly: GoImplement<valuesSorter, sort_package.Interface>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("github.com/stretchr/testify")]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ConfigState))]
[assembly: GoFieldAccess(typeof(formatState))]
[assembly: GoFieldAccess(typeof(valuesSorter))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/internal/spew/bypasssafe.go", "bypasssafe.cs", "ABZKgg==")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/internal/spew/common.go", "common.cs", "ABs+goKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCAAMQooKCgpSejoKCpgACEoKUgqiUgoKCgoKCpoKmgoKCgoKClIKUqIKClLqCqIKqgqqCgoKCgoKUgoKqhIKCgqiWgoKCgoKUloKCgpaCAAgcooKClIKCgoKCgpS2goKCxqyElKSkpKSkpKSqgqqCgoK+gpSkpKSkpKaCgoKCgpTGqoKClKyCgpQ=")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/internal/spew/config.go", "config.cs", "ACbSAQACFKIAAhaiAAIWogACFKIAAhaiAAIWogACFqIAAhSiAAIUogACFKIAAiiCqqIAAjSiqqKCgqyigoKUAAIWgg==")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/internal/spew/dump.go", "dump.cs", "ACBEiIqIAAoegoKClMyCgpSopoKCupqCgoKCgoKClIKCgoKCgpSUgoKCgpS6gpKiloKCgoKUlKiClLa2grSqiIKCgoKCgoKWpKQAAxiCgpSCmIKCgoK8uIaCgoKUuoKCgoKCgqiCgoKUAAQShIKCgqiCgoKogoKCooKUmJKUtLSCgoKClIKClIKUgqqCgoLKvLa2tra2tsaCgpS2goKCgpSUgoKmyoIABhKCgqaCgoKClIKCgpSCgoKCgoKUuIKCtoKCgoKUgoKCgoKCgoKCgpS4goKmtryCpO6igoKCgoKCpoKCgryiqqKCggACNKI=")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/internal/spew/format.go", "format.cs", "ACZeopSCgriUgqyilIKCuICCtoCCgraUggACEIKCgoKmqKSCgoKqgoK6moKCgoKCgoKUgoKCgoKClJSCgoKClLqCgpKilIKUgpKogoKCgpSUqJS2toIABRCEgoKCqIKCqIKCopSYgoKCyry2tra2trbGgoKUtoKCgpSCgoKUgqaCprqCAAYSgoKmgoKClIKClIKClIKCgoKmgraCgoKClIKCgpSCgoKUpoKmtrqCgqTugpaCgoKmgoKUgqaqgoKCAAIogg==")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/internal/spew/spew.go", "spew.cs", "ABhAogACFqIAAhaiAAIUogACFqIAAhaiAAIWogACFKIAAhSiAAIUoqqigoKU")]
// </GoSourcePositionMaps>

namespace go.github.com.stretchr.testify.@internal;

using static go.github.com.stretchr.testify.@internal.spew_package;
using fmt = go.fmt_package;
using io = go.io_package;
using reflect = go.reflect_package;
using ꓸꓸꓸany = variadic<any>;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("spew", ImportPath = "github.com/stretchr/testify/internal/spew")]
public static partial class spew_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct dumpState {}
    internal partial struct formatState {}
    internal partial struct valuesSorter {}
    public partial struct ConfigState {}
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
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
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
[GoMethodHost(typeof(spew_package.ConfigState)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class spewᴛConfigState;
[GoMethodHost(typeof(spew_package.dumpState)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class spewᴛdumpState;
[GoMethodHost(typeof(spew_package.formatState)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class spewᴛformatState;
[GoMethodHost(typeof(spew_package.valuesSorter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class spewᴛvaluesSorter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class spewᴛConfigState {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Errorf(this ж<ConfigState> Ꮡc, @string format, params ꓸꓸꓸany aʗp) => spew_package.Errorf⁔(Ꮡc, format, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Fprint(this ж<ConfigState> Ꮡc, io.Writer w, params ꓸꓸꓸany aʗp) => spew_package.Fprint⁔(Ꮡc, w, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Fprintf(this ж<ConfigState> Ꮡc, io.Writer w, @string format, params ꓸꓸꓸany aʗp) => spew_package.Fprintf⁔(Ꮡc, w, format, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Fprintln(this ж<ConfigState> Ꮡc, io.Writer w, params ꓸꓸꓸany aʗp) => spew_package.Fprintln⁔(Ꮡc, w, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Print(this ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) => spew_package.Print⁔(Ꮡc, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Printf(this ж<ConfigState> Ꮡc, @string format, params ꓸꓸꓸany aʗp) => spew_package.Printf⁔(Ꮡc, format, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Println(this ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) => spew_package.Println⁔(Ꮡc, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Sprint(this ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) => spew_package.Sprint⁔(Ꮡc, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Sprintf(this ж<ConfigState> Ꮡc, @string format, params ꓸꓸꓸany aʗp) => spew_package.Sprintf⁔(Ꮡc, format, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Sprintln(this ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) => spew_package.Sprintln⁔(Ꮡc, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static fmt.Formatter NewFormatter(this ж<ConfigState> Ꮡc, any v) => spew_package.NewFormatter⁔(Ꮡc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fdump(this ж<ConfigState> Ꮡc, io.Writer w, params ꓸꓸꓸany aʗp) => spew_package.Fdump⁔(Ꮡc, w, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Dump(this ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) => spew_package.Dump⁔(Ꮡc, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Sdump(this ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) => spew_package.Sdump⁔(Ꮡc, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> /*formatters*/ convertArgs(this ж<ConfigState> Ꮡc, slice<any> args) => spew_package.convertArgs⁔(Ꮡc, args);
}
partial class spewᴛdumpState {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void indent(this ref dumpState d) => spew_package.indent⁔(ref d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value unpackValue(this ref dumpState d, reflect.Value v) => spew_package.unpackValue⁔(ref d, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void dumpPtr(this ref dumpState d, reflect.Value v) => spew_package.dumpPtr⁔(ref d, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void dumpSlice(this ref dumpState d, reflect.Value v) => spew_package.dumpSlice⁔(ref d, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void dump(this ref dumpState d, reflect.Value v) => spew_package.dump⁔(ref d, v);
}
partial class spewᴛformatState {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string /*format*/ buildDefaultFormat(this ref formatState f) => spew_package.buildDefaultFormat⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string /*format*/ constructOrigFormat(this ref formatState f, rune verb) => spew_package.constructOrigFormat⁔(ref f, verb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value unpackValue(this ref formatState f, reflect.Value v) => spew_package.unpackValue⁔(ref f, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void formatPtr(this ref formatState f, reflect.Value v) => spew_package.formatPtr⁔(ref f, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void format(this ref formatState f, reflect.Value v) => spew_package.format⁔(ref f, v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Format(this ref formatState f, fmt.State fs, rune verb) => spew_package.Format⁔(ref f, fs, verb);
}
partial class spewᴛvaluesSorter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this ref valuesSorter s) => spew_package.Len⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this ref valuesSorter s, nint i, nint j) => spew_package.Swap⁔(ref s, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this ref valuesSorter s, nint i, nint j) => spew_package.Less⁔(ref s, i, j);
}
// </MethodForwarders>
