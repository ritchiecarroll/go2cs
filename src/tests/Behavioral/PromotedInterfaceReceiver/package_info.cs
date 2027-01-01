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
[assembly: GoImplement(typeof(generic<>), typeof(Speaker))]
[assembly: GoImplement(typeof(generic<>), typeof(Speaker), ConstraintProxy = true)]
[assembly: GoImplement(typeof(generic<>), typeof(Speaker), Promoted = true)]
[assembly: GoImplement<body, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<defined, Speaker>(Pointer = true)]
[assembly: GoImplement<defined, Speaker>]
[assembly: GoImplement<dog, SpeakCloser>]
[assembly: GoImplement<generic<@string>, Speaker>(Pointer = true)]
[assembly: GoImplement<generic<@string>, Speaker>]
[assembly: GoImplement<kennel, SpeakCloser>(Pointer = true)]
[assembly: GoImplement<kennel, Speaker>(ConstraintProxy = true)]
[assembly: GoImplement<kennel, Speaker>]
[assembly: GoImplement<outer, Speaker>(Pointer = true)]
[assembly: GoImplement<outer, Speaker>(Promoted = true)]
[assembly: GoImplement<outer, Speaker>]
[assembly: GoImplement<plain, Speaker>(Promoted = true)]
[assembly: GoImplement<plain, Speaker>]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<through, Speaker>(Pointer = true)]
[assembly: GoImplement<through, Speaker>(Promoted = true)]
[assembly: GoImplement<through, Speaker>]
[assembly: GoImplement<wrap, Speaker>(ConstraintProxy = true)]
[assembly: GoImplement<wrap, Speaker>(Promoted = true)]
[assembly: GoImplement<wrap, Speaker>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(outer))]
[assembly: GoFieldAccess(typeof(wrap))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABosggAKEICAAAsOgIAADBIAFCaQ+JCUgoKSgJKSgpSCgoKCgoKCpIKSgpSCgpSCgJKCgoKUgoKCgoKmgoKCgoKUgriCgoKSgqaCgoKCgg==", "75-75:1;99-99:1", "", "", "", "107:111,108:9,136:48,137:9")]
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
    internal partial struct body {}
    [GoTypeArgs("T")] [GoValueClone("held")] internal partial struct box<T, TΔSpeaker> {}
    internal partial struct defined {}
    internal partial struct dog {}
    [GoValueClone("v")] internal partial struct generic<V> {}
    internal partial struct kennel {}
    [GoBoxViews] internal partial struct outer {}
    internal partial struct plain {}
    internal partial struct through {}
    internal partial struct wrap {}
    public partial interface Closer {}
    public partial interface SpeakCloser {}
    public partial interface Speaker {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct plainжSpeakerΔshape : SpeakerΔshape<ж<plain>> { public static @string Speak(ж<plain> self, nint x) => self.Value.wrap.Speaker.Speak(x); }
    internal readonly partial struct throughжSpeakerΔshape : SpeakerΔshape<ж<through>> { public static @string Speak(ж<through> self, nint x) => self.Value.defined.Value.Speaker.Speak(x); }
    internal readonly partial struct wrapжSpeakerΔshape : SpeakerΔshape<ж<wrap>> { public static @string Speak(ж<wrap> self, nint x) => self.Value.Speaker.Speak(x); }
    public interface SpeakerΔshape<T> { static abstract @string Speak(T self, nint x); }
    public readonly partial struct SpeakerΔshapeOf<T> : SpeakerΔshape<T> where T : Speaker { public static @string Speak(T self, nint x) => self.Speak(x); }
    // </ShapeWitnesses>
}
