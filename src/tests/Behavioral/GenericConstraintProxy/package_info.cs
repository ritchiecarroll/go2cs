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
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "inner_T")]
[assembly: GoInlineConstraintLift("inner", 0, "inner_T")]
[assembly: GoInlineConstraintLift("innerMove", 1, "innerMove_M")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(boxed<>), "mark", "Base", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(go.GenericConstraintProxy.lib_package.Base), "mark", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(go.GenericConstraintProxy.lib_package.Base), "seal", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(held), "mark", "Base", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(held), "seal", "Base", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(marked), "mark", "own.Base", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(marked), "seal", "own.Base", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(own), "mark", "Base", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(own), "seal", "Base", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(value), "mark", "Base", PointerReceiver = true)]
[assembly: GoImplement(typeof(box<>), typeof(aller<slice<go.golib.GoTypeParameter0>>), Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(box<>), typeof(lener), ConstraintProxy = true)]
[assembly: GoImplement(typeof(box<>), typeof(mover<go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(boxed<>), typeof(go.GenericConstraintProxy.lib_package.Marked))]
[assembly: GoImplement(typeof(boxed<>), typeof(go.GenericConstraintProxy.lib_package.Marked), Pointer = true)]
[assembly: GoImplement(typeof(cell<>), typeof(setter<go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(go.GenericConstraintProxy.lib_package.Num<>), typeof(fmt_package.Stringer))]
[assembly: GoImplement(typeof(go.GenericConstraintProxy.lib_package.Running<>), typeof(go.GenericConstraintProxy.lib_package.Acc<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(go.GenericConstraintProxy.lib_package.Table<,>), typeof(go.GenericConstraintProxy.lib_package.Keyed<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(go.GenericConstraintProxy.lib_package.Walker<>), typeof(go.GenericConstraintProxy.lib_package.Each<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(sum<>), typeof(adder<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(sum<>), typeof(go.GenericConstraintProxy.lib_package.Acc<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(sum<>), typeof(go.GenericConstraintProxy.lib_package.Acc<>), Pointer = true)]
[assembly: GoImplement(typeof(sum<>), typeof(taker<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(tagged<>), typeof(go.GenericConstraintProxy.lib_package.Keyed<,>), InterfaceTypeArguments = new[] { typeof(go.GenericConstraintProxy.lib_package.Num<>), typeof(go.golib.GoTypeParameter0), typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<boxed<@string>, go.GenericConstraintProxy.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<boxed<nint>, go.GenericConstraintProxy.lib_package.Marked>]
[assembly: GoImplement<crate, into<nint>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<crate, listed<slice<@string>>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<go.GenericConstraintProxy.lib_package.Base, go.GenericConstraintProxy.lib_package.Marked>(ConstraintProxy = true)]
[assembly: GoImplement<go.GenericConstraintProxy.lib_package.Base, go.GenericConstraintProxy.lib_package.Sealed<nint>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<held, go.GenericConstraintProxy.lib_package.Marked>(ConstraintProxy = true)]
[assembly: GoImplement<held, go.GenericConstraintProxy.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<held, go.GenericConstraintProxy.lib_package.Marked>]
[assembly: GoImplement<held, go.GenericConstraintProxy.lib_package.Sealed<nint>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<held, go.GenericConstraintProxy.lib_package.Sealed<nint>>]
[assembly: GoImplement<ints, listed<slice<nint>>>]
[assembly: GoImplement<label, fmt_package.Stringer>]
[assembly: GoImplement<length, lener>]
[assembly: GoImplement<many, into<slice<nint>>>]
[assembly: GoImplement<marked, go.GenericConstraintProxy.lib_package.Marked>(ConstraintProxy = true)]
[assembly: GoImplement<marked, go.GenericConstraintProxy.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<marked, go.GenericConstraintProxy.lib_package.Sealed<nint>>(Pointer = true)]
[assembly: GoImplement<other, lener>(ConstraintProxy = true)]
[assembly: GoImplement<own, go.GenericConstraintProxy.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<own, go.GenericConstraintProxy.lib_package.Ordered<ж<own>>>(Pointer = true)]
[assembly: GoImplement<own, go.GenericConstraintProxy.lib_package.Sealed<nint>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<own, go.GenericConstraintProxy.lib_package.Sealed<nint>>(Pointer = true)]
[assembly: GoImplement<sized, go.GenericConstraintProxy.lib_package.Inner_T>(ConstraintProxy = true)]
[assembly: GoImplement<sized, go.GenericConstraintProxy.lib_package.Lener>(ConstraintProxy = true)]
[assembly: GoImplement<sized, inner_T>(ConstraintProxy = true)]
[assembly: GoImplement<sized, lener>(ConstraintProxy = true)]
[assembly: GoImplement<sized, lener>(Pointer = true)]
[assembly: GoImplement<steps, go.GenericConstraintProxy.lib_package.Mover<item>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<steps, innerMove_M<item>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<steps, mover<item>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<tally, folder<tally>>]
[assembly: GoImplement<value, go.GenericConstraintProxy.lib_package.Marked>(Pointer = true)]
[assembly: GoImplement<value, go.GenericConstraintProxy.lib_package.Marked>]
[assembly: GoImplement<word, merger<word>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(cell<>))]
[assembly: GoFieldAccess(typeof(go.GenericConstraintProxy.lib_package.Base))]
[assembly: GoFieldAccess(typeof(go.GenericConstraintProxy.lib_package.Walker<>))]
[assembly: GoFieldAccess(typeof(held))]
[assembly: GoFieldAccess(typeof(item))]
[assembly: GoFieldAccess(typeof(marked))]
[assembly: GoFieldAccess(typeof(node<>))]
[assembly: GoFieldAccess(typeof(own))]
[assembly: GoFieldAccess(typeof(sized))]
[assembly: GoFieldAccess(typeof(sum<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("assert.go", "assert.cs", "AAgUgICkooKUppCUopS0pJSmwKbCgqaCgvy4lIKCgqaClIKCgpSCgoKCgpSCgpSCkpKS", "56-60:1;81-81:1;82-82:2;83-83:3;84-84:4", "", "", "", "78:43,79:9")]
[assembly: GoPositionMap("closed.go", "closed.cs", "AAwalMKClAAKDpTAgP6gAAoMgoKCtIKSgoKigsKCkpKSkqY=")]
[assembly: GoPositionMap("elements.go", "elements.cs", "AAoQlIKCptiQlKCkgoKCpoKCgoKCgg==")]
[assembly: GoPositionMap("holder.go", "holder.cs", "ABYugoKChNSCgpaCgoKUgpSCgoKkgJKCgg==", "48-48:1", "", "", "", "51:43,52:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABAegIDokNjYkNSQ1JCUgoKCgoKCgoKC")]
[assembly: GoPositionMap("nested.go", "nested.cs", "AAwUlJC4goKmAAwSgpSCpqbApJAACQyUwoKm6oKUkPiQlIKCgg==")]
[assembly: GoPositionMap("numeric.go", "numeric.cs", "AA4YwICikJKggKKggMjo0ID40IAACAqggICikJSigsaCgoKCkoKSkoKCgoKCgg==")]
[assembly: GoPositionMap("self.go", "self.cs", "AA8aoKTSgpQACAqQlIKCgoKmgoKCgoKCgoKCkg==")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface adder<T> {}
    internal partial interface aller<T> {}
    internal partial interface folder<M> {}
    internal partial interface innerMove_M<T> {}
    internal partial interface inner_T {}
    internal partial interface into<K> {}
    internal partial interface lener {}
    internal partial interface listed<E> {}
    internal partial interface merger<T> {}
    internal partial interface mover<T> {}
    internal partial interface moverBy<T> {}
    internal partial interface setter<T> {}
    internal partial interface taker<T> {}
    internal partial struct box<T> {}
    [GoValueClone("item")] internal partial struct boxed<E> {}
    [GoValueClone("e")] internal partial struct cell<E> {}
    internal partial struct crate {}
    [GoBoxViews] internal partial struct held {}
    [GoTypeArgs("E", "L")] [GoValueClone("l")] internal partial struct holder<E, L, LΔlisted> {}
    [GoBoxViews] internal partial struct holding {}
    internal partial struct ints {}
    internal partial struct item {}
    internal partial struct label {}
    internal partial struct length {}
    internal partial struct many {}
    [GoBoxViews] internal partial struct marked {}
    [GoValueClone("v")] internal partial struct node<T> {}
    internal partial struct other {}
    internal partial struct sized {}
    internal partial struct steps {}
    internal partial struct sum<T> {}
    internal partial struct tagged<T> {}
    internal partial struct tally {}
    [GoTypeArgs("T")] [GoValueClone("root")] internal partial struct tree<T, TΔLesser> {}
    internal partial struct value {}
    internal partial struct word {}
    public partial interface Lesser<T> {}
    [GoBoxViews] public partial struct own {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸGenericConstraintProxyꓸlib() => builtin.initPackage(typeof(GenericConstraintProxy.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    [GoInit] internal static void initᴛᴛж_boxed_string_GenericConstraintProxy_lib_package_Marked() => global::go.AdapterRegistry.Register(typeof(ж<boxed<@string>>), typeof(GenericConstraintProxy.lib_package.Marked), static value => new boxedжMarked<@string>(((ж<boxed<@string>>)value)));
    internal interface lenerΔshape<T> { static abstract nint Len(T self); }
    internal interface listedΔshape<T, E> { static abstract slice<E> Each(T self); }
    internal interface moverByΔshape<TΔself, T> { static abstract void MoveBy(TΔself self, T p0); }
    internal readonly partial struct crateжlistedΔshape : listedΔshape<ж<crate>, slice<@string>> { public static slice<slice<@string>> Each(ж<crate> self) => self.Each(); }
    internal readonly partial struct itemжmoverByΔshape : moverByΔshape<ж<item>, nint> { public static void MoveBy(ж<item> self, nint p0) => self.MoveBy(p0); }
    internal readonly partial struct lenerΔshapeOf<T> : lenerΔshape<T> where T : lener { public static nint Len(T self) => self.Len(); }
    internal readonly partial struct listedΔshapeOf<T, E> : listedΔshape<T, E> where T : listed<E> { public static slice<E> Each(T self) => self.Each(); }
    internal readonly partial struct moverByΔshapeOf<TΔself, T> : moverByΔshape<TΔself, T> where TΔself : moverBy<T> { public static void MoveBy(TΔself self, T p0) => self.MoveBy(p0); }
    internal readonly partial struct nodeжLesserΔshape<T> : LesserΔshape<ж<node<T>>, ж<node<T>>> { public static bool Less(ж<node<T>> self, ж<node<T>> p0) => self.Less(p0); }
    internal readonly partial struct sizedжlenerΔshape : lenerΔshape<ж<sized>> { public static nint Len(ж<sized> self) => self.Len(); }
    public interface LesserΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    public readonly partial struct LesserΔshapeOf<TΔself, T> : LesserΔshape<TΔself, T> where TΔself : Lesser<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.tree<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛtree;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛtree {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static T min<T, TΔLesser>(this ref tree<T, TΔLesser> t, T v) where TΔLesser : struct, LesserΔshape<T, T> => main_package.min⁔<T, TΔLesser>(ref t, v);
}
// </MethodForwarders>
