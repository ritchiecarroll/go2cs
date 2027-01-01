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
using io = go.io_package;
// </ImportedTypeAliases>

using go;
using static go.LocalDefinedPromotedMethods.lib_package;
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
[assembly: GoImplement(typeof(Generic_local<,>), typeof(sizer))]
[assembly: GoImplement<Literal_local, sizer>]
[assembly: GoImplement<Run_local, io_package.Writer>(Pointer = true)]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AA0a2IIAXhSChIKCkoKCgoKCgoKCABMGgo6CgrKCABAGgoKGgoIADwiChrKC", "61-68:1", "55=go2cs/LocalDefinedPromotedMethods/lib.inner.Len", "197=Invoke/1/1/7")]
// </GoSourcePositionMaps>

namespace go.LocalDefinedPromotedMethods;

using static go.LocalDefinedPromotedMethods.lib_package;
using io = go.io_package;

[GoPackage("lib", ImportPath = "go2cs/LocalDefinedPromotedMethods/lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface sizer {}
    [GoLocalName("local")] [GoValueClone("Value")] internal partial struct Generic_local<K, V> {}
    [GoLocalName("pair")] [GoValueClone("k", "v")] internal partial struct Generic_pair<K, V> {}
    [GoLocalName("base")] internal partial struct Literal_base {}
    [GoLocalName("local")] internal partial struct Literal_local {}
    [GoBoxViews] [GoLocalName("local")] [GoAmbiguousPromotion("Len", 1)] internal partial struct Run_local {}
    [GoLocalName("base")] internal partial struct Value_base {}
    [GoBoxViews] [GoLocalName("local")] internal partial struct Value_local {}
    internal partial struct inner {}
    [GoBoxViews] public partial struct Base {}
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
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Generic_local<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛGeneric_local;
[GoMethodHost(typeof(lib_package.Literal_local)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛLiteral_local;
[GoMethodHost(typeof(lib_package.Run_local)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛRun_local;
[GoMethodHost(typeof(lib_package.Value_local)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛValue_local;
[GoMethodHost(typeof(lib_package.inner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛinner;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛGeneric_local {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len<K, V>(this Generic_local<K, V> recvᴛ) => lib_package.Len⁔<K, V>(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Set<K, V>(this ref Generic_local<K, V> recvᴛ, nint v) => lib_package.Set⁔<K, V>(ref recvᴛ, v);
}
partial class libᴛLiteral_local {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this Literal_local recvᴛ) => lib_package.Len⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Set(this ref Literal_local recvᴛ, nint v) => lib_package.Set⁔(ref recvᴛ, v);
}
partial class libᴛRun_local {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Available(this Run_local recvᴛ) => lib_package.Available⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> AvailableBuffer(this Run_local recvᴛ) => lib_package.AvailableBuffer⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> Bytes(this Run_local recvᴛ) => lib_package.Bytes⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Cap(this Run_local recvᴛ) => lib_package.Cap⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Grow(this Run_local recvᴛ, nint n) => lib_package.Grow⁔(recvᴛ, n);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock(this ж<Run_local> Ꮡrecvᴛ) => lib_package.Lock⁔(Ꮡrecvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> Next(this Run_local recvᴛ, nint n) => lib_package.Next⁔(recvᴛ, n);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) Peek(this Run_local recvᴛ, nint n) => lib_package.Peek⁔(recvᴛ, n);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this Run_local recvᴛ, slice<byte> p) => lib_package.Read⁔(recvᴛ, p);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (byte, error) ReadByte(this Run_local recvᴛ) => lib_package.ReadByte⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) ReadBytes(this Run_local recvᴛ, byte delim) => lib_package.ReadBytes⁔(recvᴛ, delim);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) ReadFrom(this Run_local recvᴛ, io.Reader r) => lib_package.ReadFrom⁔(recvᴛ, r);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (rune, nint, error) ReadRune(this Run_local recvᴛ) => lib_package.ReadRune⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) ReadString(this Run_local recvᴛ, byte delim) => lib_package.ReadString⁔(recvᴛ, delim);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Reset(this Run_local recvᴛ) => lib_package.Reset⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Set(this ref Run_local recvᴛ, nint v) => lib_package.Set⁔(ref recvᴛ, v);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this Run_local recvᴛ) => lib_package.String⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Truncate(this Run_local recvᴛ, nint n) => lib_package.Truncate⁔(recvᴛ, n);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool TryLock(this ж<Run_local> Ꮡrecvᴛ) => lib_package.TryLock⁔(Ꮡrecvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock(this ж<Run_local> Ꮡrecvᴛ) => lib_package.Unlock⁔(Ꮡrecvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error UnreadByte(this Run_local recvᴛ) => lib_package.UnreadByte⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error UnreadRune(this Run_local recvᴛ) => lib_package.UnreadRune⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this Run_local recvᴛ, slice<byte> p) => lib_package.Write⁔(recvᴛ, p);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error WriteByte(this Run_local recvᴛ, byte c) => lib_package.WriteByte⁔(recvᴛ, c);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) WriteRune(this Run_local recvᴛ, rune r) => lib_package.WriteRune⁔(recvᴛ, r);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) WriteString(this Run_local recvᴛ, @string s) => lib_package.WriteString⁔(recvᴛ, s);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) WriteTo(this Run_local recvᴛ, io.Writer w) => lib_package.WriteTo⁔(recvᴛ, w);
}
partial class libᴛValue_local {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this Value_local recvᴛ) => lib_package.Len⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Set(this ref Value_local recvᴛ, nint v) => lib_package.Set⁔(ref recvᴛ, v);
}
partial class libᴛinner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Set(this ref inner i, nint v) => lib_package.Set⁔(ref i, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this inner i) => lib_package.Len⁔(i);
}
// </MethodForwarders>
