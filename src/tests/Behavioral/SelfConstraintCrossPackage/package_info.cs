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
[assembly: GoInlineConstraintLift("biggest", 0, "biggest_T")]
[assembly: GoInlineConstraintLift("queue", 0, "queue_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<num, biggest_T<num>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.SelfConstraintCrossPackage.lib_package.Heap<,>))]
[assembly: GoFieldAccess(typeof(go.SelfConstraintCrossPackage.lib_package.Node))]
[assembly: GoFieldAccess(typeof(item))]
[assembly: GoFieldAccess(typeof(queue<,,>))]
[assembly: GoFieldAccess(typeof(tallied))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA0coP6CABEOwoKigqYADR7igoKAkqamoMiUgoKylIKygoKCgpKCgqKCgoKkgsSigICSgJKCgKSCgoKC", "54-54:1;91-91:1;92-92:2;94-94:3;98-102:4")]
// </GoSourcePositionMaps>

namespace go;

using go.SelfConstraintCrossPackage;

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
    internal partial interface biggest_T<T> {}
    internal partial interface queue_T<T> {}
    internal partial interface runner<T> {}
    internal partial struct dir {}
    internal partial struct item {}
    internal partial struct num {}
    [GoBoxViews] [GoTypeArgs("T")] internal partial struct queue<T, TΔqueue_T, TΔlibꓸLesser> {}
    [GoBoxViews] public partial struct tallied {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface biggest_TΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    internal interface queue_TΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    internal interface runnerΔshape<TΔself, T> { static abstract bool Run(TΔself self, @string p0, Action<T> p1); static abstract void Say(TΔself self, @string p0); }
    internal readonly partial struct biggest_TΔshapeOf<TΔself, T> : biggest_TΔshape<TΔself, T> where TΔself : biggest_T<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    internal readonly partial struct itemжbiggest_TΔshape : biggest_TΔshape<ж<item>, ж<item>> { public static bool Less(ж<item> self, ж<item> p0) => self.Less(p0); }
    internal readonly partial struct itemжqueue_TΔshape : queue_TΔshape<ж<item>, ж<item>> { public static bool Less(ж<item> self, ж<item> p0) => self.Less(p0); }
    internal readonly partial struct libꓸNodeжrunnerΔshape : runnerΔshape<ж<global::go.SelfConstraintCrossPackage.lib_package.Node>, ж<global::go.SelfConstraintCrossPackage.lib_package.Node>> { public static bool Run(ж<global::go.SelfConstraintCrossPackage.lib_package.Node> self, @string p0, Action<ж<global::go.SelfConstraintCrossPackage.lib_package.Node>> p1) => self.Run(p0, p1); public static void Say(ж<global::go.SelfConstraintCrossPackage.lib_package.Node> self, @string p0) => self.Say(p0); }
    internal readonly partial struct queue_TΔshapeOf<TΔself, T> : queue_TΔshape<TΔself, T> where TΔself : queue_T<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    internal readonly partial struct runnerΔshapeOf<TΔself, T> : runnerΔshape<TΔself, T> where TΔself : runner<T> { public static bool Run(TΔself self, @string p0, Action<T> p1) => self.Run(p0, p1); public static void Say(TΔself self, @string p0) => self.Say(p0); }
    // </ShapeWitnesses>
}
