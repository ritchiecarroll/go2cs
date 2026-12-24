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
[assembly: GoInlineConstraintLift("total", 0, "total_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(cache<,>), typeof(go.sync_package.Locker), ConstraintProxy = true)]
[assembly: GoImplement(typeof(definedG<>), typeof(go.sync_package.Locker), ConstraintProxy = true)]
[assembly: GoImplement(typeof(gdefined<>), typeof(getter), Pointer = true)]
[assembly: GoImplement(typeof(go.ForeignGenericInstantiations.lib_package.Guarded<,>), typeof(go.sync_package.Locker), ConstraintProxy = true)]
[assembly: GoImplement(typeof(go.ForeignGenericInstantiations.lib_package.Own<>), typeof(nexter), Pointer = true)]
[assembly: GoImplement(typeof(labels<,>), typeof(getter))]
[assembly: GoImplement(typeof(tagged<,>), typeof(getter))]
[assembly: GoImplement<chained<nint>, sync_package.Locker>(Pointer = true)]
[assembly: GoImplement<defined, go.sync_package.Locker>(ConstraintProxy = true)]
[assembly: GoImplement<defined, sync_package.Locker>(Pointer = true)]
[assembly: GoImplement<definedG<nint>, sync_package.Locker>(Pointer = true)]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Defined<@string>, nexter>(Pointer = true)]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Guarded<@string, int64>, sync_package.Locker>(Pointer = true)]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Guarded<@string, nint>, sync_package.Locker>(Pointer = true, Ordinal = 2)]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Named<@string>, nexter>(Pointer = true)]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Named<nint>, nexter>(Pointer = true, Ordinal = 2)]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Stamp<@string>, fmt_package.Stringer>]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Stamp<bool>, fmt_package.Stringer>(Pointer = true)]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Stamp<nint>, fmt_package.Stringer>(Pointer = true, Ordinal = 2)]
[assembly: GoImplement<go.ForeignGenericInstantiations.lib_package.Stamp<nint>, fmt_package.Stringer>(Ordinal = 2)]
[assembly: GoImplement<phantom<nint>, getter>(Pointer = true)]
[assembly: GoImplement<tagged<time_package.Month, timeꓸMonthᴠfmtꓸStringerΔshape>, getter>]
[assembly: GoImplement<tagged<time_package.Month, timeꓸMonthᴠfmtꓸStringerΔshape>, sync_package.Locker>(Pointer = true)]
[assembly: GoImplement<wrapped, getter>(Pointer = true)]
[assembly: GoImplement<wrapped, getter>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(cache<,>))]
[assembly: GoFieldAccess(typeof(counter))]
[assembly: GoFieldAccess(typeof(go.ForeignGenericInstantiations.lib_package.Defined<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("defined.go", "defined.cs", "AA4agICkAAYQAAkIoAAIDrKCgoKCggAKFJAAKAiQAC4auIKC5oKCgoKygoKCkpKCgoKClIKCgoKCgoKCgpSCgoKCgoCSpIKCgqKC", "108-108:1", "80=main.counter.Get")]
[assembly: GoPositionMap("main.go", "main.cs", "ACYuwoKC6oKCgoKUooKUpoKCgoKAkoCSgoKUgoKCgoKClIKUlIKCgoKAkoKCgoCSlIKQkoCSgJKAkoCSlA==", "48-48:1;49-49:2;71-71:3;75-75:4;79-79:5;80-80:6;81-81:7;82-82:8;83-83:9")]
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
    internal partial interface getter {}
    internal partial interface nexter {}
    internal partial interface total_T<E> {}
    [GoBoxViews] internal partial struct cache<K, V> {}
    [GoBoxViews] internal partial struct chain<K, T> {}
    [GoBoxViews] internal partial struct chained<T> {}
    internal partial struct counter {}
    [GoBoxViews] internal partial struct defined {}
    [GoBoxViews] internal partial struct definedG<V> {}
    [GoValueClone("tag")] internal partial struct gbase<T> {}
    [GoBoxViews] [GoValueClone("Value")] internal partial struct gdefined<T> {}
    [GoBoxViews] [GoTypeArgs("T")] [GoValueClone("item")] internal partial struct labels<T, TΔStringer> {}
    [GoBoxViews] internal partial struct phantom<T> {}
    internal partial struct plain {}
    [GoBoxViews] [GoTypeArgs("T")] [GoValueClone("Value")] internal partial struct tagged<T, TΔStringer> {}
    [GoBoxViews] internal partial struct wrapped {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignGenericInstantiationsꓸlib() => builtin.initPackage(typeof(ForeignGenericInstantiations.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface getterΔshape<T> { static abstract nint Add(T self, nint p0); static abstract nint Get(T self); }
    internal interface total_TΔshape<T, E> : getterΔshape<T> {  }
    internal readonly partial struct gdefinedжtotal_TΔshape<T> : total_TΔshape<ж<gdefined<T>>, gdefined<T>> { public static nint Add(ж<gdefined<T>> self, nint p0) => self.Add(p0); public static nint Get(ж<gdefined<T>> self) => self.Get(); }
    internal readonly partial struct getterΔshapeOf<T> : getterΔshape<T> where T : getter { public static nint Add(T self, nint p0) => self.Add(p0); public static nint Get(T self) => self.Get(); }
    internal readonly partial struct phantomжtotal_TΔshape<T> : total_TΔshape<ж<phantom<T>>, phantom<T>> { public static nint Add(ж<phantom<T>> self, nint p0) => self.Add(p0); public static nint Get(ж<phantom<T>> self) => self.Get(); }
    internal readonly partial struct total_TΔshapeOf<T, E> : total_TΔshape<T, E> where T : total_T<E> { public static nint Add(T self, nint p0) => self.Add(p0); public static nint Get(T self) => self.Get(); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    public readonly partial struct timeꓸMonthᴠfmtꓸStringerΔshape : fmtꓸStringerΔshape<global::go.time_package.Month> { public static @string String(global::go.time_package.Month self) => self.String(); }
    // </ShapeWitnesses>
}
