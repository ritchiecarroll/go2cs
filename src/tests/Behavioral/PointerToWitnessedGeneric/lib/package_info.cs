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
using static go.PointerToWitnessedGeneric.lib_package;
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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Outer<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "ABQgwICi0IAACQ6ipsKCooKmgqaQ2JKg7oI=")]
[assembly: GoPositionMap("shared.go", "shared.cs", "yJbCgoKUAAkSooKCAAwQkA==")]
// </GoSourcePositionMaps>

namespace go.PointerToWitnessedGeneric;

using static go.PointerToWitnessedGeneric.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Comparator<T> {}
    public partial interface Item<T> {}
    public partial interface Sizer {}
    [GoTypeArgs("S")] [GoValueClone("In")] public partial struct Box<S, SΔSizer> {}
    [GoTypeArgs("T")] public partial struct Equal<T, TΔItem> {}
    [GoTypeArgs("S")] public partial struct Nest<S, SΔSizer> {}
    [GoBoxViews] [GoTypeArgs("T")] public partial struct Outer<T, TΔItem> {}
    [GoTypeArgs("T", "C")] [GoValueClone("cmp")] public partial struct Store<T, C, CΔComparator> {}
    public partial struct Word {}
    public partial struct Words {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface ComparatorΔshape<TΔself, T> { static abstract bool Equals2(TΔself self, T a, T b); static abstract nint Hash1(TΔself self, T o); }
    public interface ItemΔshape<TΔself, T> { static abstract bool ΔEquals(TΔself self, T other); static abstract nint Hash(TΔself self); }
    public interface SizerΔshape<T> { static abstract nint Size(T self); }
    public readonly partial struct ComparatorΔshapeDyn<TΔself, T> : ComparatorΔshape<TΔself, T> { static global::System.Func<TΔself, T, T, bool> ᴛEquals2; public static bool Equals2(TΔself self, T a, T b) => global::go.golib.GoShapeWitness.Bind(ref ᴛEquals2, typeof(TΔself), "Equals2")(self, a, b); static global::System.Func<TΔself, T, nint> ᴛHash1; public static nint Hash1(TΔself self, T o) => global::go.golib.GoShapeWitness.Bind(ref ᴛHash1, typeof(TΔself), "Hash1")(self, o); }
    public readonly partial struct ComparatorΔshapeOf<TΔself, T> : ComparatorΔshape<TΔself, T> where TΔself : Comparator<T> { public static bool Equals2(TΔself self, T a, T b) => self.Equals2(a, b); public static nint Hash1(TΔself self, T o) => self.Hash1(o); }
    public readonly partial struct ItemΔshapeDyn<TΔself, T> : ItemΔshape<TΔself, T> { static global::System.Func<TΔself, T, bool> ᴛΔEquals; public static bool ΔEquals(TΔself self, T other) => global::go.golib.GoShapeWitness.Bind(ref ᴛΔEquals, typeof(TΔself), "ΔEquals")(self, other); static global::System.Func<TΔself, nint> ᴛHash; public static nint Hash(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛHash, typeof(TΔself), "Hash")(self); }
    public readonly partial struct ItemΔshapeOf<TΔself, T> : ItemΔshape<TΔself, T> where TΔself : Item<T> { public static bool ΔEquals(TΔself self, T other) => self.ΔEquals(other); public static nint Hash(TΔself self) => self.Hash(); }
    public readonly partial struct SizerΔshapeDyn<T> : SizerΔshape<T> { static global::System.Func<T, nint> ᴛSize; public static nint Size(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛSize, typeof(T), "Size")(self); }
    public readonly partial struct SizerΔshapeOf<T> : SizerΔshape<T> where T : Sizer { public static nint Size(T self) => self.Size(); }
    public readonly partial struct WordжItemΔshape : ItemΔshape<ж<Word>, ж<Word>> { public static bool ΔEquals(ж<Word> self, ж<Word> other) => self.ΔEquals(other); public static nint Hash(ж<Word> self) => self.Hash(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Box<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Equal<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛEqual;
[GoMethodHost(typeof(lib_package.Store<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛStore;
[GoMethodHost(typeof(lib_package.Word)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛWord;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Size<S, SΔSizer>(this ref Box<S, SΔSizer> b) where SΔSizer : struct, SizerΔshape<S> => lib_package.Size⁔<S, SΔSizer>(ref b);
}
partial class libᴛEqual {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Hash1<T, TΔItem>(this ref Equal<T, TΔItem> e, T o) where TΔItem : struct, ItemΔshape<T, T> => lib_package.Hash1⁔<T, TΔItem>(ref e, o);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Equals2<T, TΔItem>(this ref Equal<T, TΔItem> e, T a, T b) where TΔItem : struct, ItemΔshape<T, T> => lib_package.Equals2⁔<T, TΔItem>(ref e, a, b);
}
partial class libᴛStore {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (T, bool) Put<T, C, CΔComparator>(this ref Store<T, C, CΔComparator> s, T v) where CΔComparator : struct, ComparatorΔshape<C, T> => lib_package.Put⁔<T, C, CΔComparator>(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static C Comparator<T, C, CΔComparator>(this ref Store<T, C, CΔComparator> s) where CΔComparator : struct, ComparatorΔshape<C, T> => lib_package.Comparator⁔<T, C, CΔComparator>(ref s);
}
partial class libᴛWord {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Hash(this ref Word w) => lib_package.Hash⁔(ref w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ΔEquals(this ref Word w, ж<Word> Ꮡother) => lib_package.ΔEquals⁔(ref w, Ꮡother);
}
// </MethodForwarders>
