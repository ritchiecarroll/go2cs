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
using fmt = go.fmt_package;
// </ImportedTypeAliases>

using go;
using static go.WitnessGenericInterface.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "Sink_T")]
[assembly: GoInlineConstraintLift("Sink", 0, "Sink_T")]
[assembly: GoInlineConstraintLift("Sinks", 0, "Sink_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Mem<,>), typeof(Store<>), Pointer = true, InterfaceArguments = new[] { 0 })]
[assembly: GoImplement(typeof(maker<,>), typeof(Maker<>), Pointer = true, InterfaceArguments = new[] { 0 })]
[assembly: GoImplement(typeof(seen<,>), typeof(Handler<>), Pointer = true, InterfaceArguments = new[] { 0 })]
[assembly: GoImplement(typeof(seen<,>), typeof(Locally_adder<>), Pointer = true, InterfaceArguments = new[] { 0 })]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(seen<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("adapters.go", "adapters.cs", "7MrCgpQACRTSggAICqD2woaClIKUgpSClAAJEJA=")]
[assembly: GoPositionMap("lib.go", "lib.cs", "ABUekJTCggALFKKCgpSowoIAFiDSgpQACBTSgoKUAAgMkJSQgpCCwqKCpgAJDNKCABEQ0oKU")]
[assembly: GoPositionMap("setter.go", "setter.cs", "ABcesoKCgqagAAgKoA==")]
// </GoSourcePositionMaps>

namespace go.WitnessGenericInterface;

using static go.WitnessGenericInterface.lib_package;
using fmt = go.fmt_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("adder")] internal partial interface Locally_adder<T> {}
    [GoTypeArgs("T", "*T")] internal partial struct maker<T, PΔSetter> {}
    [GoTypeArgs("T")] internal partial struct seen<T, TΔObject> {}
    public partial interface Chain<T> {}
    public partial interface Handler<T> {}
    public partial interface Lister<T> {}
    public partial interface Maker<T> {}
    public partial interface Node<T> {}
    public partial interface Object {}
    public partial interface Printer<T> {}
    public partial interface Setter<T> {}
    public partial interface Sink<T> {}
    public partial interface Sink_T {}
    public partial interface Store<T> {}
    [GoTypeArgs("T")] public partial struct Handlers<T, TΔObject> {}
    public partial struct Holder<T> {}
    [GoTypeArgs("T")] public partial struct Informer<T, TΔObject> {}
    [GoTypeArgs("T", "*T")] public partial struct Made<T, PΔSetter> {}
    [GoTypeArgs("T")] public partial struct Mem<T, TΔObject> {}
    [GoTypeArgs("T")] public partial struct Printers<T, TΔStringer> {}
    [GoTypeArgs("T")] public partial struct Sinks<T, TΔSink_T> {}
    [GoTypeArgs("T")] [GoValueClone("V")] public partial struct Tin<T, TΔObject> {}
    [GoTypeArgs("T", "N")] [GoValueClone("Start")] public partial struct Walker<T, N, TΔObject, NΔNode> {}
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
    public interface NodeΔshape<TΔself, T> { static abstract bool Next(TΔself self); static abstract T Value(TΔself self); }
    public interface ObjectΔshape<T> { static abstract @string Name(T self); }
    public interface SetterΔshape<TΔself, T> { static abstract @string Get(TΔself self); static abstract void Set(TΔself self, @string s); }
    public interface Sink_TΔshape<T> { static abstract @string Name(T self); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct NodeΔshapeDyn<TΔself, T> : NodeΔshape<TΔself, T> { static global::System.Func<TΔself, bool> ᴛNext; public static bool Next(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛNext, typeof(TΔself), "Next")(self); static global::System.Func<TΔself, T> ᴛValue; public static T Value(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛValue, typeof(TΔself), "Value")(self); }
    public readonly partial struct NodeΔshapeOf<TΔself, T> : NodeΔshape<TΔself, T> where TΔself : Node<T> { public static bool Next(TΔself self) => self.Next(); public static T Value(TΔself self) => self.Value(); }
    public readonly partial struct ObjectΔshapeDyn<T> : ObjectΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct ObjectΔshapeOf<T> : ObjectΔshape<T> where T : Object { public static @string Name(T self) => self.Name(); }
    public readonly partial struct SetterΔshapeDyn<TΔself, T> : SetterΔshape<TΔself, T> { static global::System.Func<TΔself, @string> ᴛGet; public static @string Get(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGet, typeof(TΔself), "Get")(self); static global::System.Action<TΔself, @string> ᴛSet; public static void Set(TΔself self, @string s) => global::go.golib.GoShapeWitness.Bind(ref ᴛSet, typeof(TΔself), "Set")(self, s); }
    public readonly partial struct SetterΔshapeOf<TΔself, T> : SetterΔshape<TΔself, T> where TΔself : Setter<T> { public static @string Get(TΔself self) => self.Get(); public static void Set(TΔself self, @string s) => self.Set(s); }
    public readonly partial struct Sink_TΔshapeDyn<T> : Sink_TΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Sink_TΔshapeOf<T> : Sink_TΔshape<T> where T : Sink_T { public static @string Name(T self) => self.Name(); }
    public readonly partial struct fmtꓸStringerΔshapeDyn<T> : fmtꓸStringerΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.HandlerFunc<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHandlerFunc;
[GoMethodHost(typeof(lib_package.Handlers<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHandlers;
[GoMethodHost(typeof(lib_package.Informer<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛInformer;
[GoMethodHost(typeof(lib_package.Made<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMade;
[GoMethodHost(typeof(lib_package.Mem<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMem;
[GoMethodHost(typeof(lib_package.Printers<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPrinters;
[GoMethodHost(typeof(lib_package.Sinks<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSinks;
[GoMethodHost(typeof(lib_package.Tin<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTin;
[GoMethodHost(typeof(lib_package.Walker<,,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛWalker;
[GoMethodHost(typeof(lib_package.maker<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛmaker;
[GoMethodHost(typeof(lib_package.seen<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛseen;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛHandlerFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void OnAdd<T>(this HandlerFunc<T> f, T o) => lib_package.OnAdd⁔<T>(f, o);
}
partial class libᴛHandlers {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint All<T, TΔObject>(this Handlers<T, TΔObject> s, T o) where TΔObject : struct, ObjectΔshape<T> => lib_package.All⁔<T, TΔObject>(s, o);
}
partial class libᴛInformer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetHandler<T, TΔObject>(this ref Informer<T, TΔObject> i, Handler<T> h) where TΔObject : struct, ObjectΔshape<T> => lib_package.SetHandler⁔<T, TΔObject>(ref i, h);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Add<T, TΔObject>(this ref Informer<T, TΔObject> i, T o) where TΔObject : struct, ObjectΔshape<T> => lib_package.Add⁔<T, TΔObject>(ref i, o);
}
partial class libᴛMade {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Use<T, PΔSetter>(this Made<T, PΔSetter> m, @string s) /* where P : Setter[T] (erased: P renders as ж<T>) */ where PΔSetter : struct, SetterΔshape<ж<T>, T> => lib_package.Use⁔<T, PΔSetter>(m, s);
}
partial class libᴛMem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void OnAdd<T, TΔObject>(this ref Mem<T, TΔObject> m, T o) where TΔObject : struct, ObjectΔshape<T> => lib_package.OnAdd⁔<T, TΔObject>(ref m, o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<T> List<T, TΔObject>(this ref Mem<T, TΔObject> m) where TΔObject : struct, ObjectΔshape<T> => lib_package.List⁔<T, TΔObject>(ref m);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (T found, bool ok) Get<T, TΔObject>(this ref Mem<T, TΔObject> m, @string name) where TΔObject : struct, ObjectΔshape<T> => lib_package.Get⁔<T, TΔObject>(ref m, name);
}
partial class libᴛPrinters {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static slice<@string> /*out*/ Print<T, TΔStringer>(this Printers<T, TΔStringer> p, T v) where TΔStringer : struct, fmtꓸStringerΔshape<T> => lib_package.Print⁔<T, TΔStringer>(p, v);
}
partial class libᴛSinks {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint /*sum*/ Put<T, TΔSink_T>(this ref Sinks<T, TΔSink_T> s, T o) where TΔSink_T : struct, Sink_TΔshape<T> => lib_package.Put⁔<T, TΔSink_T>(ref s, o);
}
partial class libᴛTin {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Name<T, TΔObject>(this ref Tin<T, TΔObject> b) where TΔObject : struct, ObjectΔshape<T> => lib_package.Name⁔<T, TΔObject>(ref b);
}
partial class libᴛWalker {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string First<T, N, TΔObject, NΔNode>(this Walker<T, N, TΔObject, NΔNode> w) where TΔObject : struct, ObjectΔshape<T> where NΔNode : struct, NodeΔshape<N, T> => lib_package.First⁔<T, N, TΔObject, NΔNode>(w);
}
partial class libᴛmaker {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static ж<T> Make<T, PΔSetter>(this ref maker<T, PΔSetter> m, @string s) /* where P : Setter[T] (erased: P renders as ж<T>) */ where PΔSetter : struct, SetterΔshape<ж<T>, T> => lib_package.Make⁔<T, PΔSetter>(ref m, s);
}
partial class libᴛseen {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void OnAdd<T, TΔObject>(this ref seen<T, TΔObject> s, T o) where TΔObject : struct, ObjectΔshape<T> => lib_package.OnAdd⁔<T, TΔObject>(ref s, o);
}
// </MethodForwarders>
