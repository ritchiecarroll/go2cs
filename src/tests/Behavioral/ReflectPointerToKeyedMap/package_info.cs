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
[assembly: GoPositionMap("channels.go", "channels.cs", "ABMmooLKgoKCgoKCgpSC5g==", "", "", "24=SliceOf/1/2/1,TypeOf/2/4/1,SliceOf/2/2/1,TypeOf/3/4/1,ChanOf/1/1/2,Elem/2/2/2,PointerTo/2/3/2,PointerTo/3/3/2,TypeOf/4/4/2;46=TypeOf/3/4/1,SliceOf/1/1/1,Elem/4/5/1,ChanDir/3/3/1,TypeOf/4/4/1,Elem/5/5/1")]
[assembly: GoPositionMap("main.go", "main.cs", "AB0uAAsYooKCggAeFoKCgoKCgoKCgoKCgoKCgoKClIKWqIKCgtQ=", "", "", "30=TypeOf/1/9/1,TypeOf/2/9/2,TypeOf/3/9/3,TypeOf/4/9/4,TypeOf/5/9/5,TypeOf/6/9/6,TypeOf/7/9/7,TypeOf/8/9/8,TypeOf/9/9/9;48=Interface/1/1/1,TypeOf/2/6/1,Type/2/2/1,Elem/1/2/1,TypeOf/3/6/1,Elem/2/2/1,TypeOf/4/6/2,SliceOf/1/2/2,TypeOf/5/6/2,SliceOf/2/2/3,TypeOf/6/6/3,PointerTo/2/2/3;101=TypeOf/3/4/1,New/1/1/1,Type/1/1/1,Elem/4/8/1,Elem/5/8/1,Key/3/4/1,TypeOf/4/4/1,SliceOf/1/1/1,Elem/6/8/1,Elem/7/8/1,Elem/8/8/1,Key/4/4/1")]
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
    internal partial struct behind {}
    internal partial struct done {}
    internal partial struct feed {}
    internal partial struct holder {}
    internal partial struct lists {}
    internal partial struct of<T> {}
    [GoDescriptorType(Self = typeof(/*<-*/channel<global::go.golib.SendChanᴅ<nint>>))] internal partial struct relay {}
    public partial struct ByName {}
    public partial struct ByRow {}
    public partial struct Deep {}
    public partial struct Inner {}
    public partial struct Of {}
    public partial struct One {}
    public partial struct Queue {}
    public partial struct Row {}
    public partial struct Sum {}
    public partial struct Sums {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
