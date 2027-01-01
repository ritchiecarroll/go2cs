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
using static go.WitnessOfAForeignEmbed.lib_package;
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABMkooKClJSQ+NCAopD+woKUlKKSlMKClKiQAAkSwoKUlLKC", "44-44:1")]
// </GoSourcePositionMaps>

namespace go.WitnessOfAForeignEmbed;

using static go.WitnessOfAForeignEmbed.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Entity {}
    public partial interface Failure {}
    public partial interface Item {}
    [GoTypeArgs("E")] public partial struct Store<E, EΔEntity> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessOfAForeignEmbedꓸdeep() => builtin.initPackage(typeof(go.WitnessOfAForeignEmbed.deep_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface EntityΔshape<T> : fmtꓸStringerΔshape<T> { static abstract nint ID(T self); }
    public interface FailureΔshape<T> : errorΔshape<T> { static abstract nint Code(T self); }
    public interface ItemΔshape<T> : fmtꓸStringerΔshape<T>, deepꓸHolderΔshape<T, nint>, EntityΔshape<T> { static abstract @string Show(T self); static abstract @string Title(T self); }
    public interface deepꓸHolderΔshape<T, V> { static abstract V Held(T self); }
    public interface errorΔshape<T> { static abstract @string Error(T self); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public interface netꓸErrorΔshape<T> : errorΔshape<T> { static abstract bool Temporary(T self); static abstract bool Timeout(T self); }
    public readonly partial struct EntityΔshapeDyn<T> : EntityΔshape<T> { static global::System.Func<T, nint> ᴛID; public static nint ID(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛID, typeof(T), "ID")(self); static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct EntityΔshapeOf<T> : EntityΔshape<T> where T : Entity { public static nint ID(T self) => self.ID(); public static @string String(T self) => self.String(); }
    public readonly partial struct FailureΔshapeDyn<T> : FailureΔshape<T> { static global::System.Func<T, nint> ᴛCode; public static nint Code(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛCode, typeof(T), "Code")(self); static global::System.Func<T, @string> ᴛError; public static @string Error(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛError, typeof(T), "Error")(self); }
    public readonly partial struct FailureΔshapeOf<T> : FailureΔshape<T> where T : Failure { public static nint Code(T self) => self.Code(); public static @string Error(T self) => self.Error(); }
    public readonly partial struct ItemΔshapeDyn<T> : ItemΔshape<T> { static global::System.Func<T, nint> ᴛHeld; public static nint Held(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛHeld, typeof(T), "Held")(self); static global::System.Func<T, nint> ᴛID; public static nint ID(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛID, typeof(T), "ID")(self); static global::System.Func<T, @string> ᴛShow; public static @string Show(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛShow, typeof(T), "Show")(self); static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); static global::System.Func<T, @string> ᴛTitle; public static @string Title(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛTitle, typeof(T), "Title")(self); }
    public readonly partial struct ItemΔshapeOf<T> : ItemΔshape<T> where T : Item { public static nint Held(T self) => self.Held(); public static nint ID(T self) => self.ID(); public static @string Show(T self) => self.Show(); public static @string String(T self) => self.String(); public static @string Title(T self) => self.Title(); }
    public readonly partial struct deepꓸHolderΔshapeOf<T, V> : deepꓸHolderΔshape<T, V> where T : go.WitnessOfAForeignEmbed.deep_package.Holder<V> { public static V Held(T self) => self.Held(); }
    public readonly partial struct errorΔshapeOf<T> : errorΔshape<T> where T : error { public static @string Error(T self) => self.Error(); }
    public readonly partial struct fmtꓸStringerΔshapeDyn<T> : fmtꓸStringerΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    public readonly partial struct netꓸErrorΔshapeDyn<T> : netꓸErrorΔshape<T> { static global::System.Func<T, @string> ᴛError; public static @string Error(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛError, typeof(T), "Error")(self); static global::System.Func<T, bool> ᴛTemporary; public static bool Temporary(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛTemporary, typeof(T), "Temporary")(self); static global::System.Func<T, bool> ᴛTimeout; public static bool Timeout(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛTimeout, typeof(T), "Timeout")(self); }
    public readonly partial struct netꓸErrorΔshapeOf<T> : netꓸErrorΔshape<T> where T : net_package.Error { public static @string Error(T self) => self.Error(); public static bool Temporary(T self) => self.Temporary(); public static bool Timeout(T self) => self.Timeout(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Store<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛStore;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛStore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Store<E, EΔEntity>> Add<E, EΔEntity>(this ж<Store<E, EΔEntity>> Ꮡs, params variadic<E> xsʗp) where EΔEntity : struct, EntityΔshape<E> => lib_package.Add⁔<E, EΔEntity>(Ꮡs, xsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String<E, EΔEntity>(this ref Store<E, EΔEntity> s) where EΔEntity : struct, EntityΔshape<E> => lib_package.String⁔<E, EΔEntity>(ref s);
}
// </MethodForwarders>
