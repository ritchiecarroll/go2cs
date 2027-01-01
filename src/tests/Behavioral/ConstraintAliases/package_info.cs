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
[assembly: GoDynamicTypeLift("696e746572666163657b4d657373616765282920737472696e677d", "Messagerᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b53657428737472696e67293b20436f6e73747261696e74416c69617365732e4d657373616765727d", "Setterᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b53686f77282920737472696e673b20436f6e73747261696e74416c69617365732e4e756d416c6961737d", "inlM_T")]
[assembly: GoInlineConstraintLift("inlM", 0, "inlM_T")]
[assembly: GoTypeAlias("AnyAlias", "object")]
[assembly: GoTypeAlias("IntGetter", "go.main_package.Getter<nint>")]
[assembly: GoTypeAlias("Messager", "go.main_package.Messagerᴛ1")]
[assembly: GoTypeAlias("MessagerAgain", "go.main_package.Messagerᴛ1")]
[assembly: GoTypeAlias("Setter", "go.main_package.Setterᴛ1")]
[assembly: GoTypeAlias("ShowAlias", "go.main_package.Shower")]
[assembly: GoTypeAlias("Stringish", "go.fmt_package.Stringer")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Celsius), typeof(NumString<Celsius>))]
[assembly: GoImplement(typeof(Celsius), typeof(go.ConstraintAliases.cmplib_package.NumStrᴛ1<Celsius>))]
[assembly: GoImplement(typeof(Deg), typeof(NumShow2<Deg>))]
[assembly: GoImplement(typeof(Deg), typeof(NumShow<Deg>))]
[assembly: GoImplement(typeof(Deg), typeof(inlM_T<Deg>))]
[assembly: GoImplement<Celsius, fmt_package.Stringer>]
[assembly: GoImplement<Deg, CmpShow>]
[assembly: GoImplement<Deg, NumOf<nint>>]
[assembly: GoImplement<Deg, Shower>(Pointer = true)]
[assembly: GoImplement<box, Getter<nint>>]
[assembly: GoImplement<label, go.fmt_package.Stringer>(ConstraintProxy = true)]
[assembly: GoImplement<note, Messagerᴛ1>(ConstraintProxy = true)]
[assembly: GoImplement<note, Messagerᴛ1>(Pointer = true)]
[assembly: GoImplement<note, Setterᴛ1>(ConstraintProxy = true)]
[assembly: GoImplement<word, Messagerᴛ1>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(note))]
[assembly: GoFieldAccess(typeof(stack<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("aliasfold.go", "aliasfold.cs", "AD52uJS4kJSQlJCUkJSQlKKCgpSmkJSQlJCUkJSQ9KimkJTCgpSmgoKCpoKCgoKC")]
[assembly: GoPositionMap("aliaspointer.go", "aliaspointer.cs", "ABgmgriUkJSgpNKClKbCgpSmwoKm+JCUgoKCgqKCgoKC", "59-59:1")]
[assembly: GoPositionMap("main.go", "main.cs", "ABo4AAwWlJSgpJSUlJSUkJSQlJCUkJSQuKCkgoKCgoKCgoKCgoI=")]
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
    internal partial interface inlM_T<ΔT> {}
    internal partial struct box {}
    internal partial struct label {}
    internal partial struct note {}
    internal partial struct set<K> {}
    internal partial struct stack<T> {}
    internal partial struct word {}
    public partial interface Cmp {}
    public partial interface CmpShow {}
    public partial interface Getter<T> {}
    public partial interface Messagerᴛ1 {}
    public partial interface NumOf<T> {}
    public partial interface NumOrStr<ΔT> {}
    public partial interface NumShow2<ΔT> {}
    public partial interface NumShow<ΔT> {}
    public partial interface NumString<ΔT> {}
    public partial interface Number<ΔT> {}
    public partial interface Setterᴛ1 {}
    public partial interface Shower {}
    public partial interface SliceOf<E> {}
    public partial struct Celsius {}
    public partial struct Deg {}
    public partial struct Name {}
    public partial struct Row {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct noteжMessagerΔshape : MessagerΔshape<ж<note>> { public static @string Message(ж<note> self) => self.Message(); }
    public interface MessagerΔshape<T> { static abstract @string Message(T self); }
    public readonly partial struct MessagerΔshapeDyn<T> : MessagerΔshape<T> { static global::System.Func<T, @string> ᴛMessage; public static @string Message(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛMessage, typeof(T), "Message")(self); }
    public readonly partial struct MessagerΔshapeOf<T> : MessagerΔshape<T> where T : Messager { public static @string Message(T self) => self.Message(); }
    // </ShapeWitnesses>
}
