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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<guard, recoverer>]
[assembly: GoImplement<wrap, recoverer>(Promoted = true)]
[assembly: GoImplement<wrapper, closer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(chain))]
[assembly: GoFieldAccess(typeof(conn))]
[assembly: GoFieldAccess(typeof(server))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAoYkoCA6IKCkoCAyIKCuIIAESCCgpaigoKClKKCgoKWooKCgpSigoKClKKCgoKUooKCgpaigoKClKKCgoCSlKKCgoKUooKCgpSigoKCAAYQooKCgpSigoKC2KKCgoKWooKCgoKCgpSigoKUgpaigoKCpIKWooKCgoKCgoKC7oCAgAAIDtKCgoKUwoKCgoIAChCigoKCAAkMoIDagoKC6qKCgqaCgMiCgoKmgoKUgoCSgJKAkoCSgJKAkoCAgJKAkoCSgJKAkoCSgJKAkoCSgICSgJKAkoCSgJKAkoKAkg==", "99-99:1;247-247:1;252-256:1;262-262:1;263-263:2;264-264:3;265-265:4;266-266:5;267-267:6;268-268:7;269-269:8;270-270:9;271-271:10;272-272:11;273-273:12;274-274:13;275-275:14;276-276:15;277-277:16;278-278:17;279-279:18;280-280:19;281-281:20;282-282:21;284-284:22", "", "", "74:17,82:17,90:17,98:17,106:17,114:17,132:17,140:17,148:17,169:17,255:17,265:25", "331:39,332:9")]
[assembly: GoPositionMap("nested.go", "nested.cs", "AAoUgICiAAsYoICilJKAgKSClJKCgoKCgpKCsoKCgpKCgoKCgpKCgoKCgpKCgoKCkoKCgoKCgoKCgoKCgpKCkpSClIKCkoKCgpKCgoKSgoKCgpSCgoKCpoCA", "32-37:1;38-43:2;44-49:3;50-55:4;56-60:5;61-66:6;67-73:7;74-80:8;82-87:9;88-91:10;92-97:11;94-94:11.1", "", "47=Invoke/1/1/5;54=Invoke/1/1/5;64=Invoke/1/1/5;71=Invoke/1/1/5;78=Invoke/1/1/4;84=Invoke/1/1/5;91=Invoke/1/1/6;98=Invoke/1/1/6;108=Invoke/1/1/5;115=Invoke/1/1/3;120=Invoke/1/1/5")]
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
    internal partial interface closer {}
    internal partial interface recoverer {}
    [GoTypeArgs("T")] [GoValueClone("c")] internal partial struct box<T, TΔcloser> {}
    [GoBoxViews] internal partial struct chain {}
    internal partial struct common {}
    internal partial struct conn {}
    [GoBoxViews] internal partial struct embedded {}
    internal partial struct guard {}
    internal partial struct holder {}
    internal partial struct latch {}
    internal partial struct list {}
    internal partial struct nested {}
    internal partial struct row {}
    [GoBoxViews] internal partial struct server {}
    [GoBoxViews] internal partial struct sharing {}
    internal partial struct tags {}
    internal partial struct tally {}
    internal partial struct wrap {}
    internal partial struct wrapper {}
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
    internal interface closerΔshape<T> { static abstract void Close(T self); static abstract void Pass(T self, channel<bool> gate, channel<bool> done); }
    internal readonly partial struct closerΔshapeOf<T> : closerΔshape<T> where T : closer { public static void Close(T self) => self.Close(); public static void Pass(T self, channel<bool> gate, channel<bool> done) => self.Pass(gate, done); }
    internal readonly partial struct connжcloserΔshape : closerΔshape<ж<conn>> { public static void Close(ж<conn> self) => self.Close(); public static void Pass(ж<conn> self, channel<bool> gate, channel<bool> done) => self.Pass(gate, done); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.box<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛbox;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛbox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void use<T, TΔcloser>(this ж<box<T, TΔcloser>> Ꮡb, T next) where TΔcloser : struct, closerΔshape<T> => main_package.use⁔<T, TΔcloser>(Ꮡb, next);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void spawn<T, TΔcloser>(this ref box<T, TΔcloser> b, T next, channel<bool> done) where TΔcloser : struct, closerΔshape<T> => main_package.spawn⁔<T, TΔcloser>(ref b, next, done);
}
// </MethodForwarders>
