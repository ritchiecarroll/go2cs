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
using static go.main_package;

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
[assembly: GoImplement<code, error>]
[assembly: GoImplement<failure, error>(Pointer = true)]
[assembly: GoImplement<go.net.netip_package.Addr, go.SlicesOfPointersToGenerics.lib_package.Keyed>]
[assembly: GoImplement<own, fmt_package.Stringer>]
[assembly: GoImplement<own, go.SlicesOfPointersToGenerics.lib_package.Keyed>]
[assembly: GoImplement<p, go.SlicesOfPointersToGenerics.lib_package.Namer>(Pointer = true)]
[assembly: GoImplement<pt, fmt_package.Stringer>(Pointer = true)]
[assembly: GoImplement<time_package.Duration, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Duration, go.SlicesOfPointersToGenerics.lib_package.Keyed>]
[assembly: GoImplement<time_package.Month, go.SlicesOfPointersToGenerics.lib_package.Keyed>]
[assembly: GoImplement<v, go.SlicesOfPointersToGenerics.lib_package.Namer>]
[assembly: GoImplement<visitor, go.go.ast_package.Visitor>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.go.ast_package.BlockStmt))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.Field))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.FieldList))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.FuncLit))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.FuncType))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.Ident))]
[assembly: GoFieldAccess(typeof(p))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("errors.go", "errors.cs", "AA4YuJTCgoKUpqCUoraiggAJCrCApoKigoKQkqCQkqCSgoKCgoKQkoKgkoKg", "29-29:1;46-46:1;47-47:2;47-47:3;48-48:4;54-54:5;56-56:6;58-58:7")]
[assembly: GoPositionMap("main.go", "main.cs", "ABEmgoKU6ti4lKCAoqCAosCAoqCAooKigoKUopCSgpSg+IKCgoK2poKCgpCkkoKCgoKCgoKCgoKCgoKCoICAkoKCgoKCgoKCkJKCwqSCgpSCgoKCkoCCpICCtICCpJSUgg==", "49-49:1;53-53:1;68-71:1;70-70:1.1;87-87:2;96-96:3;99-99:4;109-120:5", "", "", "", "83:91,84:9")]
[assembly: GoPositionMap("values.go", "values.cs", "AA4c2JaCgoKCgoKCgoKS")]
// </GoSourcePositionMaps>

namespace go;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct code {}
    internal partial struct failure {}
    [GoTypeArgs("E")] internal partial struct group<E, EΔerror, EΔlibꓸerror> {}
    internal partial struct opts {}
    internal partial struct own {}
    internal partial struct p {}
    internal partial struct pt {}
    internal partial struct v {}
    internal partial struct visitor {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸSlicesOfPointersToGenericsꓸlib() => builtin.initPackage(typeof(SlicesOfPointersToGenerics.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸast() => builtin.initPackage(typeof(global::go.go.ast_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸparser() => builtin.initPackage(typeof(global::go.go.parser_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸnetip() => builtin.initPackage(typeof(net.netip_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct failureжerrorΔshape : errorΔshape<ж<failure>> { public static @string Error(ж<failure> self) => self.Error(); }
    public interface errorΔshape<T> { static abstract @string Error(T self); }
    public readonly partial struct errorΔshapeOf<T> : errorΔshape<T> where T : error { public static @string Error(T self) => self.Error(); }
    // </ShapeWitnesses>
}
