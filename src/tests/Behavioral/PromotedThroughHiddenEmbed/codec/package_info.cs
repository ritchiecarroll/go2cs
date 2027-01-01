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
using static go.PromotedThroughHiddenEmbed.codec_package;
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
[assembly: GoImplement<Decoder, decoderI>(Promoted = true)]
[assembly: GoImplement<Encoder, encoderI>(Promoted = true)]
[assembly: GoImplement<Handle, decoderI>(Promoted = true)]
[assembly: GoImplement<decHolder, decoderI>(Promoted = true)]
[assembly: GoImplement<decImpl, decoderI>(Pointer = true)]
[assembly: GoImplement<encImpl, encoderI>(Pointer = true)]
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
[assembly: GoPositionMap("codec.go", "codec.cs", "AB4ygoKClKaCgriC2ICQogAJDpSUlg==")]
[assembly: GoPositionMap("conn.go", "conn.cs", "AA8UgICigICigICAooCAgKKggKKAgICkgoKCgg==")]
[assembly: GoPositionMap("gauge.go", "gauge.cs", "ABQYgICigpKAgICylII=", "15-15:1")]
[assembly: GoPositionMap("stamp.go", "stamp.cs", "AAsQkqCigICi")]
// </GoSourcePositionMaps>

namespace go.PromotedThroughHiddenEmbed;

using static go.PromotedThroughHiddenEmbed.codec_package;
using ꓸꓸꓸnint = variadic<nint>;

[GoPackage("codec")]
public static partial class codec_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface decoderI {}
    internal partial interface encoderI {}
    internal partial struct @base {}
    internal partial struct decHolder {}
    internal partial struct decImpl {}
    internal partial struct encImpl {}
    internal partial struct face {}
    internal partial struct meter {}
    public partial struct Conn {}
    public partial struct Decoder {}
    public partial struct Dial {}
    public partial struct Encoder {}
    public partial struct Gauge {}
    public partial struct Handle {}
    [GoValueClone("Items")] public partial struct Pool<T> {}
    public partial struct Stamp {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(codec_package.Decoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class codecᴛDecoder;
[GoMethodHost(typeof(codec_package.Stamp)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class codecᴛStamp;
[GoMethodHost(typeof(codec_package.@base)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class codecᴛbase;
[GoMethodHost(typeof(codec_package.decImpl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class codecᴛdecImpl;
[GoMethodHost(typeof(codec_package.encImpl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class codecᴛencImpl;
[GoMethodHost(typeof(codec_package.meter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class codecᴛmeter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class codecᴛDecoder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Bytes(this ref Decoder d) => codec_package.Bytes⁔(ref d);
}
partial class codecᴛStamp {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Show(this Stamp s) => codec_package.Show⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Many(this Stamp s, params ꓸꓸꓸnint nʗp) => codec_package.Many⁔(s, nʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Next(this Stamp s, nint n) => codec_package.Next⁔(s, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Send(this Stamp s, channel<@string> c) => codec_package.Send⁔(s, c);
}
partial class codecᴛbase {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Close(this ref @base b) => codec_package.Close⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Log(this ref @base b, @string s) => codec_package.Log⁔(ref b, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Flush(this ref @base b) => codec_package.Flush⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Add(this ref @base b, nint n) => codec_package.Add⁔(ref b, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Many(this ref @base b, params ꓸꓸꓸnint nʗp) => codec_package.Many⁔(ref b, nʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Run(this ref @base b, channel<bool> done) => codec_package.Run⁔(ref b, done);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Send(this ref @base b, @string s, channel<bool> done) => codec_package.Send⁔(ref b, s, done);
}
partial class codecᴛdecImpl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Decode(this ref decImpl d, any v) => codec_package.Decode⁔(ref d, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void MustDecode(this ref decImpl d, any v) => codec_package.MustDecode⁔(ref d, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint NumBytesRead(this ref decImpl d) => codec_package.NumBytesRead⁔(ref d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isBytes(this ref decImpl d) => codec_package.isBytes⁔(ref d);
}
partial class codecᴛencImpl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Encode(this ref encImpl e, any v) => codec_package.Encode⁔(ref e, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void MustEncode(this ref encImpl e, any v) => codec_package.MustEncode⁔(ref e, v);
}
partial class codecᴛmeter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Turn(this ref meter m, nint d) => codec_package.Turn⁔(ref m, d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, @string) Both(this ref meter m) => codec_package.Both⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Reset(this ref meter m) => codec_package.Reset⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Func<nint> Counter(this ж<meter> Ꮡm) => codec_package.Counter⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Read(this meter m) => codec_package.Read⁔(m);
}
// </MethodForwarders>
