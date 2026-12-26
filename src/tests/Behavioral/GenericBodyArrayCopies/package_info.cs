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
using strings = go.strings_package;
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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(recvDuo), typeof(recvCoreShower<recvDuo>))]
[assembly: GoImplement<A3, putter>]
[assembly: GoImplement<coords, keyed>]
[assembly: GoImplement<coords, narrow>]
[assembly: GoImplement<recvRec, recvShower>]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cell<>))]
[assembly: GoFieldAccess(typeof(Stack<>))]
[assembly: GoFieldAccess(typeof(Wrap<>))]
[assembly: GoFieldAccess(typeof(keyedSlot<>))]
[assembly: GoFieldAccess(typeof(recvKeep<>))]
[assembly: GoFieldAccess(typeof(recvRec))]
[assembly: GoFieldAccess(typeof(slot<>))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("wholeassign.cs", 462, 9, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("constraint.go", "constraint.cs", "AC9QoKKgAA8SwICkwoKCpqKCgoKmooKCgoKmooKCgoKCggAKFMKCgoKCgoKCpqCAgKSCgJKCgoKCgoKCgoI=", "104-104:1")]
[assembly: GoPositionMap("main.go", "main.cs", "ABMugpKggKSQtJSCgqaUlKCklIKCopSmgoKCppSigqbCgoLqgtigpMCk0oKCAAgMkJTAppC8lMKCqtKCgpSmwoKUzoCApKDolKCkpIKCpqKCpsKCgoKUgoKClKqUgICkgoKmooKCpqKCgqbCgoKUqKKCgoKUpqKCpqKCpqKklIKqsqSClIKmsqSCgpSoooKigqSCgpSmlqKCooKkgoKU7KKCooKkgoKUpqKCooKkgoKUyrDswoKClKKCkoKW0oKClKaU0oKClKyCgoKylKaCgqKU6oKCopSmgoKCgpSCgoKUgoKClIKClIKCgoKUgoKClIKCgpSCgoKUgoKClIKCgpSCgoKUgoKClJaCgoKCgpaCgoKCgoKUgoKCgoKClIKCgoKCgpaCgoKWgoKCgoKCgoKCloKCgpSCgpSCgoKClIKCgpSCkoKUgoKCgpSCgpSCgICAkIKCkIKUgoKCgoKClIKCgpSCoJKClIKCgpSCgoKUgoKUgoKClIKSgoKUgoKAgICSgpyCgoKCgoKClIKCgpSCgoKCgoKClIKCgoKCgoKUgoKCgoKCgoKCgpSCgoKCgoKUgoKAkoKCkJKClIKCgpSCgoKCgoKUgoKClJSClJQ=", "252-252:1;268-268:1;284-284:1;297-297:1;511-511:1;526-528:2;545-545:3;569-569:4;576-576:5;638-638:6;641-641:7")]
[assembly: GoPositionMap("namedresult.go", "namedresult.cs", "AAYQ8oKCgoLG8oKCgoKmwoCSgoKCpuKCgoKUptKCgoKmwpKCgoK4soKCgqbSgoKCptKCgqKmgpKSgoKSgoKCgg==", "25-25:1;49-54:1;88-88:1", "", "85=Invoke/1/1/5", "", "44:56,45:9")]
[assembly: GoPositionMap("receivers.go", "receivers.cs", "AAsaoKKggKKgyKCQorAACA6goqCAoqCkoJCisAAXJsCAgJLAgICS0ICAksCQgJLSkoKSwICAksKCgoLCgoKUkqCAgJKgkICSwoKSgoKCwoKAgICClMKCgoKClNKCgoKClMKCgoKCpsCAgJLCgoKCgpLAkICSwICAgJLCgpCAkoKowICAosCAgKLAgJCAksCAkICSwICQgJSCgoKCgoKAkoCSgoKCgJKAkoKCgoKCgoKCgoKCgoKCgoKCgoKCgg==", "80-80:1;116-116:1;126-126:1;134-134:1;135-135:2;139-139:3;140-140:4", "", "", "264:17,273:27,274:23,275:17,285:17,294:17,295:23", "361:55,362:9")]
[assembly: GoPositionMap("sameassign.go", "sameassign.cs", "ABks4qKCopSm4oKigqbCgqKmwoKipsKCgrKm0oKipqKCsqaigoLEpqKCoqaigqKmooKCpsKSptKCgpSSkoKmwoKSptKCgpKm0oKCkqbCgpKmwoKipsKCsqbCgqKmwoKm0oKCopSmopKCopSm0qSilKbygoKCgoKUgoKCkoKCgpKCkpKCgoKCgoKCgqaCgoKC", "170-174:1;189-194:1;220-220:1;221-221:2")]
[assembly: GoPositionMap("wholeassign.go", "wholeassign.cs", "ABowsoKCprKCgqaygoKmsoKCpqKCgqaygoKmgoKCgqaCgoKCprKCgoKmspKCprKCgpSmspKCgriigrSmooKCprKCgqbSgoKmsoKCprKCgoKmwoKClKbCkoKUkoKUgqagpLKygqagtMKSkoKCpqKCgoKCgoKCAAkU0oKCptKCgqbSgoKmwoKCpuKCgpSm4qKClJKClOrCgoKmwoKCptKSgpSogoKUpqKUpsCk0rKCsoKmgoKCgoKCgpKSgoKCgoKygoKClIKUgoKC", "96-100:1;150-153:1;154-157:2;173-176:1;181-181:1;231-234:1;235-238:2;257-260:1;289-289:1;289-289:2;290-290:3;290-290:4;291-291:5;291-291:6;299-310:7;302-307:7.1;312-312:8;314-314:9", "165=main.bay[...].shown;281=main.gate[...].shown;283=main.gate[...].shown", "129=Invoke/1/1/4;212=Invoke/1/1/3;256=Invoke/1/1/3;349=Invoke/1/1/3;355=Invoke/1/1/3;393=Invoke/1/1/3", "259:27")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;
using strings = go.strings_package;
using ꓸꓸꓸstring = variadic<@string>;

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
    internal partial interface integers<ΔT> {}
    internal partial interface integersTwice<ΔT> {}
    internal partial interface keyed {}
    internal partial interface labeled {}
    internal partial interface narrow {}
    internal partial interface putter {}
    internal partial interface recvCoreShower<ΔT> {}
    internal partial interface recvShower {}
    internal partial interface sized {}
    internal partial interface sizedKey {}
    internal partial interface triple<ΔT> {}
    [GoValueClone("V")] internal partial struct bay<E> {}
    [GoValueClone("a")] internal partial struct bunch<E> {}
    internal partial struct cell {}
    internal partial struct coords {}
    [GoValueClone("V")] internal partial struct gate<E> {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct keyedSlot<S> {}
    [GoValueClone("at")] internal partial struct mark {}
    internal partial struct point {}
    [GoValueClone("s")] internal partial struct rack<E> {}
    internal partial struct recvDuo {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct recvKeep<T> {}
    [GoValueClone("a")] internal partial struct recvRec {}
    [GoValueClone("v")] internal partial struct setter<T> {}
    internal partial struct sharing<S> {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct slot<S> {}
    [GoValueClone("v")] internal partial struct tray<P> {}
    internal partial struct trio {}
    [GoValueClone("V")] internal partial struct twin<E> {}
    [GoValueClone("Arr")] public partial struct A {}
    public partial struct A3 {}
    [GoValueClone("v")] public partial struct Box<T> {}
    [GoValueClone("v")] public partial struct Cell<T> {}
    public partial struct Stack<E> {}
    [GoValueClone("v")] public partial struct Tally<T> {}
    [GoValueClone("V")] public partial struct Wrap<E> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.recvDuo)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛrecvDuo;
[GoMethodHost(typeof(main_package.recvRec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛrecvRec;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛrecvDuo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void show(this recvDuo d, @string tag) => main_package.show⁔(d, tag);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void send(this recvDuo d, channel/*<-*/<@string> c, channel<bool> w) => main_package.send⁔(d, c, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void join(this recvDuo d, ж<strings.Builder> Ꮡb) => main_package.join⁔(d, Ꮡb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string val(this recvDuo d) => main_package.val⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void many(this recvDuo d, params ꓸꓸꓸstring xsʗp) => main_package.many⁔(d, xsʗp);
}
partial class mainᴛrecvRec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void show(this recvRec r, @string tag) => main_package.show⁔(r, tag);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void send(this recvRec r, channel/*<-*/<@string> c, channel<bool> w) => main_package.send⁔(r, c, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void join(this recvRec r, ж<strings.Builder> Ꮡb) => main_package.join⁔(r, Ꮡb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string val(this recvRec r) => main_package.val⁔(r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void many(this recvRec r, params ꓸꓸꓸstring xsʗp) => main_package.many⁔(r, xsʗp);
}
// </MethodForwarders>
