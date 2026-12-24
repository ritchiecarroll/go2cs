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
[assembly: GoDynamicTypeLift("7374727563747b462066756e63285b325d696e742920696e747d", "structs_i")]
[assembly: GoDynamicTypeLift("7374727563747b462066756e63285b335d696e742920696e747d", "structs_iᴛ1")]
[assembly: GoTypeAlias("Hash", "System.Func<go.array<byte>, go.array<nint>>")]
[assembly: GoTypeAlias("Nest", "System.Func<System.Func<go.channel/*<-*/<nint>, go.array<nint>>, (System.Action<go./*<-*/channel<nint>>, go.error)>")]
[assembly: GoTypeAlias("Watch", "System.Func<go./*<-*/channel<nint>, go.array<nint>, go.channel/*<-*/<go.@string>>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<App, Watcher>]
[assembly: GoImplement<Module, Watcher>(Pointer = true)]
[assembly: GoImplement<Module, Watcher>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Fields))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAwkoKKgotigoqCisKKCggAfKqKCgoLMgpSgoqAADAiCgoKCgoKCgoKCgoKUgqaClIKCgoKCgoKCkpSwAAoSAAkKoKSQkqSCoKKWgrCigqaSgoKCgoKUlIKmgoaSppKUtLS0tLaSgJKSlJSCgpSAkoKCgg==", "97-97:1;100-100:2;106-106:3;109-109:4;114-114:5;116-116:6;117-117:7;120-120:8;120-120:9;125-125:10;125-125:11;125-125:12;130-143:13;145-147:14;148-148:15;149-149:16;152-152:17;166-169:18;167-167:18.1;177-177:19", "109=main.Module.Watch;110=main.Module.Watch;125=main.Module.Watch;168=main.Module.Watch", "153=MethodByName/1/2/1,Type/1/8/1,TypeOf/5/20/1,TypeOf/6/20/1,TypeFor/1/1/1,TypeOf/7/20/2,Elem/1/14/2,TypeOf/8/20/2,Elem/2/14/2,TypeOf/9/20/2,Elem/3/14/2,Invoke/1/3/2,Field/1/5/2,Type/2/8/2,Field/2/5/3,Interface/1/2/3,TypeOf/10/20/3,Field/3/5/3,Addr/1/1/3,Type/3/8/3,Elem/4/14/3,in/1/2/3,out/1/2/3,out/2/2/3,MethodByName/2/2/4,Call/1/1/4,Type/4/8/4,Hasher/1/1/4,TypeOf/11/20/4,Invoke/2/3/4,Elem/5/14/4,Field/4/5/4,Index/1/1/4,Type/5/8/4,TypeOf/12/20/5,Elem/6/14/5,TypeOf/13/20/5,Elem/7/14/5,TypeOf/14/20/5,Elem/8/14/5,Invoke/3/3/5,Elem/9/14/5,Field/5/5/5,Elem/10/14/5,Type/6/8/5,in/2/2/6,Elem/11/14/6,Elem/12/14/6,TypeOf/15/20/6,Zero/1/1/6,Type/7/8/6,TypeOf/16/20/7,New/1/2/7,Elem/13/14/7,Type/8/8/7,TypeOf/17/20/7,New/2/2/7,Interface/2/2/7,TypeOf/18/20/7,Elem/14/14/7,TypeOf/19/20/8,TypeOf/20/20/8,FuncOf/1/1/8;168=TypeOf/4/11/1,TypeOf/5/11/1,MethodByName/1/1/1,Type/1/4/1,TypeOf/6/11/1,TypeFor/1/1/1,TypeOf/7/11/2,Elem/1/8/2,Invoke/1/6/2,Invoke/2/6/2,Field/1/3/2,Type/2/4/2,in/1/1/2,Invoke/3/6/2,Elem/2/8/2,TypeOf/8/11/2,Elem/3/8/2,Field/2/3/3,ValueOf/1/1/3,MapIndex/1/1/3,Type/3/4/3,Field/3/3/3,Interface/1/1/3,TypeOf/9/11/3,Elem/4/8/3,Invoke/4/6/3,SliceOf/1/1/3,MakeSlice/1/1/3,Index/1/1/3,Type/4/4/3,TypeOf/10/11/4,Invoke/5/6/4,MapOf/1/1/4,Elem/5/8/4,Invoke/6/6/4,PointerTo/1/1/4,Elem/6/8/4,TypeOf/11/11/4,Elem/7/8/4,Elem/8/8/4;178=TypeOf/4/5/1,TypeFor/1/1/1,Invoke/1/3/1,Invoke/2/3/1,Elem/1/3/1,TypeOf/5/5/1,Elem/2/3/1,Invoke/3/3/1,ChanOf/1/1/1,Elem/3/3/1;258=Invoke/1/1/3", "", "260:47,261:13")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct structs_i {}
    internal partial struct structs_iᴛ1 {}
    public partial interface Watcher {}
    public partial struct App {}
    [GoBoxViews] public partial struct Fields {}
    public partial struct Module {}
    [GoValueClone("A", "B")] public partial struct Pair<T> {}
    // </TypeAccessibility>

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

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.Module)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛModule;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛModule {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static /*[2]*/ array<nint> Hash(this ref Module m, /*[4]*/ array<byte> k) => main_package.Hash⁔(ref m, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static channel/*<-*/<@string> Watch(this Module m, /*<-*/channel<nint> c, /*[3]*/ array<nint> n) => main_package.Watch⁔(m, c, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (/*func(<-)*/ Action</*<-*/channel<nint>> r, error e) Nest(this ref Module m, /*func(->)([2])*/ Func<channel/*<-*/<nint>, array<nint>> _) => main_package.Nest⁔(ref m, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static /*func([4])([2])*/ Hash Hasher(this ж<Module> Ꮡm) => main_package.Hasher⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Use(this ref Module m, /*func([4])([2])*/ Hash h, /*func(<-,[3])(->)*/ Watch w) => main_package.Use⁔(ref m, h, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static /*func(<-,[3])(->)*/ slice<Watch> Chain(this ref Module _, /*func([4])([2])*/ slice<Hash> hs, /*func(<-,[3])(->)*/ map<@string, ж<Watch>> m) => main_package.Chain⁔(ref _, hs, m);
}
// </MethodForwarders>
