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
using static go.CallerThroughEveryForm.lib_package;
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
[assembly: GoImplement<Box, Deep>(Pointer = true)]
[assembly: GoImplement<Box, Multi>(Pointer = true)]
[assembly: GoImplement<Box, Sink>(Pointer = true)]
[assembly: GoImplement<Emb, Sink>(Pointer = true)]
[assembly: GoImplement<EmbI, Sink>(Promoted = true)]
[assembly: GoImplement<EmbI, Sink>]
[assembly: GoImplement<EmbP, Deep>]
[assembly: GoImplement<EmbP, Multi>]
[assembly: GoImplement<EmbP, Sink>(Pointer = true)]
[assembly: GoImplement<EmbP, Sink>]
[assembly: GoImplement<Fn, Sink>]
[assembly: GoImplement<Front, Sink>(Pointer = true)]
[assembly: GoImplement<Gen<@string>, Sink>(Pointer = true)]
[assembly: GoImplement<Gen<nint>, Sink>(Pointer = true)]
[assembly: GoImplement<Ref, Deep>(Pointer = true)]
[assembly: GoImplement<Ref, Multi>(Pointer = true)]
[assembly: GoImplement<Ref, Sink>(Pointer = true)]
[assembly: GoImplement<Str, Sink>(Pointer = true)]
[assembly: GoImplement<Str, Sink>]
[assembly: GoImplement<Val, Deep>(Pointer = true)]
[assembly: GoImplement<Val, Deep>]
[assembly: GoImplement<Val, Multi>(Pointer = true)]
[assembly: GoImplement<Val, Multi>]
[assembly: GoImplement<Val, Sink>(Pointer = true)]
[assembly: GoImplement<Val, Sink>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Box))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "AAkUxoKCgpSCgpQAEBiAkICiopKClJKAkAAIEqKCgpKClLKCgpKkoICAoqCAkOqAkKKgkKKSgJDKgJDIgJAABxCAkIAAERqCgpSogpSCloCAooCAooCAoqCAooCAooCAooCAoqCA", "111-111:1")]
// </GoSourcePositionMaps>

namespace go.CallerThroughEveryForm;

using static go.CallerThroughEveryForm.lib_package;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("lib", ImportPath = "go2cs/CallerThroughEveryForm/lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Deep {}
    public partial interface Multi {}
    public partial interface Sink {}
    [GoBoxViews] public partial struct Box {}
    public partial struct Emb {}
    public partial struct EmbI {}
    public partial struct EmbP {}
    public partial struct Front {}
    [GoValueClone("v")] public partial struct Gen<T> {}
    public partial struct Ref {}
    public partial struct Str {}
    public partial struct Val {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Box)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Fn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFn;
[GoMethodHost(typeof(lib_package.Front)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFront;
[GoMethodHost(typeof(lib_package.Gen<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛGen;
[GoMethodHost(typeof(lib_package.Ref)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛRef;
[GoMethodHost(typeof(lib_package.Str)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛStr;
[GoMethodHost(typeof(lib_package.Val)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛVal;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Info(this ж<Box> Ꮡb, @string msg) => lib_package.Info⁔(Ꮡb, msg);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Infof(this ж<Box> Ꮡb, @string format, params ꓸꓸꓸany argsʗp) => lib_package.Infof⁔(Ꮡb, format, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Outer(this ж<Box> Ꮡb, @string msg) => lib_package.Outer⁔(Ꮡb, msg);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint inner(this ж<Box> Ꮡb, @string msg) => lib_package.inner⁔(Ꮡb, msg);
}
partial class libᴛFn {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Info(this Fn f, @string msg) => lib_package.Info⁔(f, msg);
}
partial class libᴛFront {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Info(this ref Front f, @string msg) => lib_package.Info⁔(ref f, msg);
}
partial class libᴛGen {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Info<T>(this ref Gen<T> g, @string msg) => lib_package.Info⁔<T>(ref g, msg);
}
partial class libᴛRef {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Info(this ref Ref r, @string msg) => lib_package.Info⁔(ref r, msg);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Infof(this ref Ref r, @string format, params ꓸꓸꓸany argsʗp) => lib_package.Infof⁔(ref r, format, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Outer(this ref Ref r, @string msg) => lib_package.Outer⁔(ref r, msg);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint inner(this ref Ref r, @string msg) => lib_package.inner⁔(ref r, msg);
}
partial class libᴛStr {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Info(this Str s, @string msg) => lib_package.Info⁔(s, msg);
}
partial class libᴛVal {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Info(this Val v, @string msg) => lib_package.Info⁔(v, msg);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Infof(this Val v, @string format, params ꓸꓸꓸany argsʗp) => lib_package.Infof⁔(v, format, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Outer(this Val v, @string msg) => lib_package.Outer⁔(v, msg);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint inner(this Val v, @string msg) => lib_package.inner⁔(v, msg);
}
// </MethodForwarders>
