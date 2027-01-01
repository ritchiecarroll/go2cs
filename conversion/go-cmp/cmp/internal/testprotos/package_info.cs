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
using static go.github.com.google.go_cmp.cmp.@internal.testprotos_package;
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
[assembly: GoImplement<Dirt, proto>(Promoted = true)]
[assembly: GoImplement<Dish, proto>(Promoted = true)]
[assembly: GoImplement<Donkey, proto>(Promoted = true)]
[assembly: GoImplement<Dreamer, proto>(Promoted = true)]
[assembly: GoImplement<Eagle, proto>(Promoted = true)]
[assembly: GoImplement<Germ, proto>(Promoted = true)]
[assembly: GoImplement<Goat, proto>(Promoted = true)]
[assembly: GoImplement<MetaData, proto>(Promoted = true)]
[assembly: GoImplement<Restrictions, proto>(Promoted = true)]
[assembly: GoImplement<Sadistic, proto>(Promoted = true)]
[assembly: GoImplement<Slap, proto>(Promoted = true)]
[assembly: GoImplement<Wizard, proto>(Promoted = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("github.com/google/go-cmp/cmp")]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/internal/testprotos/protos.go", "protos.cs", "AAgOgoKUABMk")]
// </GoSourcePositionMaps>

namespace go.github.com.google.go_cmp.cmp.@internal;

using static go.github.com.google.go_cmp.cmp.@internal.testprotos_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("testprotos", ImportPath = "github.com/google/go-cmp/cmp/internal/testprotos")]
public static partial class testprotos_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface proto {}
    internal partial struct notComparable {}
    public partial interface Message {}
    public partial struct Dirt {}
    public partial struct Dish {}
    public partial struct Donkey {}
    public partial struct Donkey_States {}
    public partial struct Dreamer {}
    public partial struct Dreamer_MissingCalls {}
    public partial struct Dreamer_States {}
    public partial struct Eagle {}
    public partial struct Eagle_MissingCalls {}
    public partial struct Eagle_States {}
    public partial struct Germ {}
    public partial struct Goat {}
    public partial struct Goat_States {}
    public partial struct HoneyStatus {}
    public partial struct MetaData {}
    public partial struct PoisonType {}
    public partial struct Restrictions {}
    public partial struct Sadistic {}
    public partial struct Slap {}
    public partial struct Slap_States {}
    public partial struct Stringer {}
    public partial struct SummerType {}
    public partial struct Wizard {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(testprotos_package.Stringer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class testprotosᴛStringer;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class testprotosᴛStringer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Stringer s) => testprotos_package.String⁔(ref s);
}
// </MethodForwarders>
