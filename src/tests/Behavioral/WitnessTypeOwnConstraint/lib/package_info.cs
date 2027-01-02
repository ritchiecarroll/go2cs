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
using static go.WitnessTypeOwnConstraint.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4c6162656c282920737472696e677d", "heap_S")]
[assembly: GoDynamicTypeLift("696e746572666163657b53697a65282920696e747d", "stack_S")]
[assembly: GoInlineConstraintLift("heap", 0, "heap_S")]
[assembly: GoInlineConstraintLift("stack", 0, "stack_S")]
[assembly: GoTypeAlias("IDPredicate", "go.WitnessTypeOwnConstraint.lib_package.Named<go.WitnessTypeOwnConstraint.lib_package.HasID, go.WitnessTypeOwnConstraint.lib_package.HasIDΔshapeOf<go.WitnessTypeOwnConstraint.lib_package.HasID>>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Item, Both>(Pointer = true)]
[assembly: GoImplement<Item, Labeler>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Holder<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("hidden.go", "hidden.cs", "AA4QwoKUptAADArCgpSm0AAMCsKClKbSgqawgAAJCtCkoA==")]
[assembly: GoPositionMap("lib.go", "lib.cs", "ABYcooKClKjSgqKCpqjQptAACQrQpKCU0oKUAAoQ0oKmoNqClJS+oJaygqaylKSmoA==")]
[assembly: GoPositionMap("lists.go", "lists.cs", "ABQikJSigqKCpgAJEJCUooKmooKCpgAJEMKCAAoQooKylKaigoKUAAoQlKKCspSm2g==")]
[assembly: GoPositionMap("lower.go", "lower.cs", "AA8YgqaUooKUprKC7PqQAA4eooKClA==")]
[assembly: GoPositionMap("twice.go", "twice.cs", "ACI2wKaQ")]
// </GoSourcePositionMaps>

namespace go.WitnessTypeOwnConstraint;

using static go.WitnessTypeOwnConstraint.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoTypeArgs("S")] internal partial struct heap<S, SΔheap_S> {}
    public partial interface Both {}
    public partial interface HasID {}
    public partial interface Labeled {}
    public partial interface Labeler {}
    public partial interface Marked {}
    public partial interface Sender {}
    public partial interface Stamped {}
    public partial interface heap_S {}
    public partial interface narrow {}
    public partial interface stack_S {}
    public partial struct Any<Δobject> {}
    [GoValueClone("V")] public partial struct Box<T> {}
    public partial struct Branches {}
    [GoValueClone("It")] public partial struct Concealed<item> {}
    [GoTypeArgs("T")] public partial struct Cursor<T, TΔHasID> {}
    [GoValueClone("Obj")] public partial struct Event<Δobject> {}
    [GoTypeArgs("T")] public partial struct FilteredList<T, TΔHasID> {}
    public partial struct Funcs<Δobject> {}
    public partial struct Held<key, item> {}
    public partial struct Hidden {}
    [GoTypeArgs("S")] public partial struct Holder<S, SΔLabeler> {}
    public partial struct Item {}
    public partial struct Lists<item> {}
    [GoTypeArgs("Δobject")] public partial struct Named<Δobject, ΔobjectΔHasID> {}
    [GoTypeArgs("S")] [GoValueClone("ΔS")] public partial struct Seal<S, SΔStamped> {}
    [GoTypeArgs("S")] public partial struct Shelf<S, SΔBoth, SΔLabeler> {}
    public partial struct Tags {}
    public partial struct Texts {}
    [GoTypeArgs("T")] public partial struct View<T, TΔHasID> {}
    [GoTypeArgs("S")] public partial struct Wide<S, SΔBoth, SΔLabeler> {}
    [GoTypeArgs("S")] public partial struct Yard<S, SΔBoth, SΔnarrow> {}
    [GoTypeArgs("S")] public partial struct pile<S, SΔnarrow> {}
    public partial struct secret {}
    [GoTypeArgs("S")] public partial struct stack<S, SΔstack_S> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface BothΔshape<T> : LabelerΔshape<T> { static abstract nint Size(T self); }
    public interface HasIDΔshape<T> { static abstract @string ID(T self); }
    public interface LabeledΔshape<T> { static abstract @string Label(T self); static abstract @string Mark(T self); }
    public interface LabelerΔshape<T> { static abstract @string Label(T self); }
    public interface MarkedΔshape<T> { static abstract @string Mark(T self); static abstract nint Size(T self); }
    public interface StampedΔshape<T> : LabeledΔshape<T>, MarkedΔshape<T> { new static abstract @string Mark(T self); }
    public interface heap_SΔshape<T> { static abstract @string Label(T self); }
    public interface narrowΔshape<T> { static abstract nint Size(T self); }
    public interface stack_SΔshape<T> { static abstract nint Size(T self); }
    public readonly partial struct BothΔshapeDyn<T> : BothΔshape<T> { static global::System.Func<T, @string> ᴛLabel; public static @string Label(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛLabel, typeof(T), "Label")(self); static global::System.Func<T, nint> ᴛSize; public static nint Size(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛSize, typeof(T), "Size")(self); }
    public readonly partial struct BothΔshapeOf<T> : BothΔshape<T> where T : Both { public static @string Label(T self) => self.Label(); public static nint Size(T self) => self.Size(); }
    public readonly partial struct HasIDΔshapeDyn<T> : HasIDΔshape<T> { static global::System.Func<T, @string> ᴛID; public static @string ID(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛID, typeof(T), "ID")(self); }
    public readonly partial struct HasIDΔshapeOf<T> : HasIDΔshape<T> where T : HasID { public static @string ID(T self) => self.ID(); }
    public readonly partial struct ItemжBothΔshape : BothΔshape<ж<Item>> { public static @string Label(ж<Item> self) => self.Label(); public static nint Size(ж<Item> self) => self.Size(); }
    public readonly partial struct ItemжLabelerΔshape : LabelerΔshape<ж<Item>> { public static @string Label(ж<Item> self) => self.Label(); }
    public readonly partial struct LabeledΔshapeOf<T> : LabeledΔshape<T> where T : Labeled { public static @string Label(T self) => self.Label(); public static @string Mark(T self) => self.Mark(); }
    public readonly partial struct LabelerΔshapeDyn<T> : LabelerΔshape<T> { static global::System.Func<T, @string> ᴛLabel; public static @string Label(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛLabel, typeof(T), "Label")(self); }
    public readonly partial struct LabelerΔshapeOf<T> : LabelerΔshape<T> where T : Labeler { public static @string Label(T self) => self.Label(); }
    public readonly partial struct MarkedΔshapeOf<T> : MarkedΔshape<T> where T : Marked { public static @string Mark(T self) => self.Mark(); public static nint Size(T self) => self.Size(); }
    public readonly partial struct StampedΔshapeDyn<T> : StampedΔshape<T> { static global::System.Func<T, @string> ᴛLabel; public static @string Label(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛLabel, typeof(T), "Label")(self); static global::System.Func<T, @string> ᴛMark; public static @string Mark(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛMark, typeof(T), "Mark")(self); static global::System.Func<T, nint> ᴛSize; public static nint Size(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛSize, typeof(T), "Size")(self); }
    public readonly partial struct StampedΔshapeOf<T> : StampedΔshape<T> where T : Stamped { public static @string Label(T self) => self.Label(); public static @string Mark(T self) => self.Mark(); public static nint Size(T self) => self.Size(); }
    public readonly partial struct heap_SΔshapeDyn<T> : heap_SΔshape<T> { static global::System.Func<T, @string> ᴛLabel; public static @string Label(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛLabel, typeof(T), "Label")(self); }
    public readonly partial struct heap_SΔshapeOf<T> : heap_SΔshape<T> where T : heap_S { public static @string Label(T self) => self.Label(); }
    public readonly partial struct modelsꓸBranchжHasIDΔshape : HasIDΔshape<ж<global::go.WitnessTypeOwnConstraint.models_package.Branch>> { public static @string ID(ж<global::go.WitnessTypeOwnConstraint.models_package.Branch> self) => self.ID(); }
    public readonly partial struct narrowΔshapeDyn<T> : narrowΔshape<T> { static global::System.Func<T, nint> ᴛSize; public static nint Size(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛSize, typeof(T), "Size")(self); }
    public readonly partial struct narrowΔshapeOf<T> : narrowΔshape<T> where T : narrow { public static nint Size(T self) => self.Size(); }
    public readonly partial struct secretжHasIDΔshape : HasIDΔshape<ж<secret>> { public static @string ID(ж<secret> self) => self.ID(); }
    public readonly partial struct stack_SΔshapeDyn<T> : stack_SΔshape<T> { static global::System.Func<T, nint> ᴛSize; public static nint Size(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛSize, typeof(T), "Size")(self); }
    public readonly partial struct stack_SΔshapeOf<T> : stack_SΔshape<T> where T : stack_S { public static nint Size(T self) => self.Size(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Any<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛAny;
[GoMethodHost(typeof(lib_package.Box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Concealed<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛConcealed;
[GoMethodHost(typeof(lib_package.Cursor<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCursor;
[GoMethodHost(typeof(lib_package.FilteredList<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFilteredList;
[GoMethodHost(typeof(lib_package.Funcs<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFuncs;
[GoMethodHost(typeof(lib_package.Hidden)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHidden;
[GoMethodHost(typeof(lib_package.Holder<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHolder;
[GoMethodHost(typeof(lib_package.Item)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛItem;
[GoMethodHost(typeof(lib_package.Named<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNamed;
[GoMethodHost(typeof(lib_package.Seal<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSeal;
[GoMethodHost(typeof(lib_package.Shelf<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛShelf;
[GoMethodHost(typeof(lib_package.Wide<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛWide;
[GoMethodHost(typeof(lib_package.Yard<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛYard;
[GoMethodHost(typeof(lib_package.heap<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛheap;
[GoMethodHost(typeof(lib_package.pile<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛpile;
[GoMethodHost(typeof(lib_package.secret)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛsecret;
[GoMethodHost(typeof(lib_package.stack<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛstack;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛAny {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Update<Δobject>(this Any<Δobject> _, Event<Δobject> e) => lib_package.Update⁔<Δobject>(_, e);
}
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (T, bool) Get<T>(this ref Box<T> b) => lib_package.Get⁔<T>(ref b);
}
partial class libᴛConcealed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count<item>(this Concealed<item> c) => lib_package.Count⁔<item>(c);
}
partial class libᴛCursor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (T, nint) Selected<T, TΔHasID>(this ref Cursor<T, TΔHasID> c) where TΔHasID : struct, HasIDΔshape<T> => lib_package.Selected⁔<T, TΔHasID>(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string SelectedID<T, TΔHasID>(this ref Cursor<T, TΔHasID> c) where TΔHasID : struct, HasIDΔshape<T> => lib_package.SelectedID⁔<T, TΔHasID>(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (nint index, bool found) Find<T, TΔHasID>(this ref Cursor<T, TΔHasID> c, Func<T, bool> want) where TΔHasID : struct, HasIDΔshape<T> => lib_package.Find⁔<T, TΔHasID>(ref c, want);
}
partial class libᴛFilteredList {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsFiltering<T, TΔHasID>(this ref FilteredList<T, TΔHasID> l) where TΔHasID : struct, HasIDΔshape<T> => lib_package.IsFiltering⁔<T, TΔHasID>(ref l);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static slice<T> Items<T, TΔHasID>(this ref FilteredList<T, TΔHasID> l) where TΔHasID : struct, HasIDΔshape<T> => lib_package.Items⁔<T, TΔHasID>(ref l);
}
partial class libᴛFuncs {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Create<Δobject>(this Funcs<Δobject> f, Event<Δobject> e) => lib_package.Create⁔<Δobject>(f, e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Update<Δobject>(this Funcs<Δobject> f, Event<Δobject> e) => lib_package.Update⁔<Δobject>(f, e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (Δobject, bool) Last<Δobject>(this Funcs<Δobject> f, Δobject none) => lib_package.Last⁔<Δobject>(f, none);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Funcs<Δobject>> Record<Δobject>(this ж<Funcs<Δobject>> Ꮡf, params variadic<Δobject> itemsʗp) => lib_package.Record⁔<Δobject>(Ꮡf, itemsʗp);
}
partial class libᴛHidden {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count(this ref Hidden h) => lib_package.Count⁔(ref h);
}
partial class libᴛHolder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string All<S, SΔLabeler>(this ref Holder<S, SΔLabeler> h) where SΔLabeler : struct, LabelerΔshape<S> => lib_package.All⁔<S, SΔLabeler>(ref h);
}
partial class libᴛItem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Label(this ref Item i) => lib_package.Label⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Size(this ref Item i) => lib_package.Size⁔(ref i);
}
partial class libᴛNamed {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Update<Δobject, ΔobjectΔHasID>(this Named<Δobject, ΔobjectΔHasID> _, Event<Δobject> e) where ΔobjectΔHasID : struct, HasIDΔshape<Δobject> => lib_package.Update⁔<Δobject, ΔobjectΔHasID>(_, e);
}
partial class libᴛSeal {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Text<S, SΔStamped>(this Seal<S, SΔStamped> s) where SΔStamped : struct, StampedΔshape<S> => lib_package.Text⁔<S, SΔStamped>(s);
}
partial class libᴛShelf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Holder<S, SΔLabeler>> Get<S, SΔBoth, SΔLabeler>(this Shelf<S, SΔBoth, SΔLabeler> s, @string k) where SΔBoth : struct, BothΔshape<S> where SΔLabeler : struct, LabelerΔshape<S> => lib_package.Get⁔<S, SΔBoth, SΔLabeler>(s, k);
}
partial class libᴛWide {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static ж<Holder<S, SΔLabeler>> Narrow<S, SΔBoth, SΔLabeler>(this ref Wide<S, SΔBoth, SΔLabeler> w) where SΔBoth : struct, BothΔshape<S> where SΔLabeler : struct, LabelerΔshape<S> => lib_package.Narrow⁔<S, SΔBoth, SΔLabeler>(ref w);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint /*n*/ Sum<S, SΔBoth, SΔLabeler>(this ref Wide<S, SΔBoth, SΔLabeler> w) where SΔBoth : struct, BothΔshape<S> where SΔLabeler : struct, LabelerΔshape<S> => lib_package.Sum⁔<S, SΔBoth, SΔLabeler>(ref w);
}
partial class libᴛYard {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Total<S, SΔBoth, SΔnarrow>(this Yard<S, SΔBoth, SΔnarrow> y) where SΔBoth : struct, BothΔshape<S> where SΔnarrow : struct, narrowΔshape<S> => lib_package.Total⁔<S, SΔBoth, SΔnarrow>(y);
}
partial class libᴛheap {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string /*r*/ all<S, SΔheap_S>(this heap<S, SΔheap_S> p) where SΔheap_S : struct, heap_SΔshape<S> => lib_package.all⁔<S, SΔheap_S>(p);
}
partial class libᴛpile {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint /*n*/ Total<S, SΔnarrow>(this ref pile<S, SΔnarrow> p) where SΔnarrow : struct, narrowΔshape<S> => lib_package.Total⁔<S, SΔnarrow>(ref p);
}
partial class libᴛsecret {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ID(this ref secret s) => lib_package.ID⁔(ref s);
}
partial class libᴛstack {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint /*n*/ Total<S, SΔstack_S>(this ref stack<S, SΔstack_S> p) where SΔstack_S : struct, stack_SΔshape<S> => lib_package.Total⁔<S, SΔstack_S>(ref p);
}
// </MethodForwarders>
