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
[assembly: GoImplement<H, Speaker>(Promoted = true)]
[assembly: GoImplement<H, Speaker>]
[assembly: GoImplement<Num, G<nint>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(H))]
[assembly: GoFieldAccess(typeof(PT))]
[assembly: GoFieldAccess(typeof(inner))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(table))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("hot.go", "hot.cs", "AAYSgqSmgqSmgoKCgoKUlICSgA==", "30-30:1;31-31:2")]
[assembly: GoPositionMap("literals.go", "literals.cs", "ABAkgICkkoCAooCAooCAooCAopKAgKKAgICioICioP6AgKKAgKKAgKSCgJKClIKAkoCSgJKAkoCSgoKmgJKAkoCSgJKAkoCSgICigJKCgqaAgJKAgICCgoKCgICAgpSCgoKAgIDagoCSgJKAoqaCgICigKKmooKQxoKAkoCSgLaCgICSgICAgKaCgoKCgpSCgoKC", "41-41:1;46-46:1;47-47:2;48-48:3;49-49:4;50-50:5;51-55:6;56-56:7;57-57:8;58-58:9;59-59:10;60-60:11;61-61:12;62-62:13;62-62:13.1;63-63:14;64-68:15;69-69:16;70-70:17;71-76:18;74-74:18.1;77-81:19;80-80:19.1;80-80:19.1.1;86-86:1;87-87:2;88-88:3;93-93:1;94-94:2;100-100:1;104-104:1;105-105:2;106-106:3;110-110:1;111-111:2", "", "", "", "91:38,92:9,185:51,186:9")]
[assembly: GoPositionMap("main.go", "main.cs", "AA4UABYugoKAkoKClICAooCAooCAooCAooCAooCAooCAooCAooCAooCAooCAooCAooCAooCAooCAooCAooCAoqCAooCAgKKAgICigICAooCAgKKAgICAooCAooCAooCQooCAgKKAkKKAgICigpSUgoKCpoKklIKUxoL4lIKUpICAgJCigICAkKKggJCAgJKggICigICAoqKCgqSAgICkgICigICigICigICigICigICigICigICigICigICigICigICigICigICigICigICigICigoKCgoK2gICiwICioICioICApJSCgICAtICAgKKAgKKAgICigICAooCAgKKAgICigICAooCAopKggICigICA9IIADSKykJKQpICSgJKAgJKAkoCSgJKApICSgJKAooCSgJKAkoCSgJKAgJKAkoCSgJKAkoCSgJKAkoCSgJKAkoCigJKAkoCSgJKAkoCAgKKAgICQkoCAkoCAkoDQgICkooLMgJDUkJKQkqCSoJKgkpCkgICAgJKCkICAkoCAgJKCgg==", "35-35:1;103-103:1;104-104:1;105-105:1;148-148:1;181-181:1;182-182:2;184-184:3;185-185:4;186-186:5;187-187:6;188-188:7;189-189:8;190-190:9;192-192:10;193-193:11;194-194:12;195-195:13;196-196:14;197-197:15;198-198:16;199-199:17;200-200:18;201-201:19;202-202:20;203-203:21;204-204:22;205-205:23;206-206:24;207-207:25;208-208:26;209-209:27;210-210:28;211-211:29;212-212:30;213-213:31;214-214:32;215-215:33;216-216:34;217-217:35;217-217:35.1;218-218:36;218-218:36.1;219-219:37;220-220:38;221-221:39;231-231:40;231-231:41;233-233:42;234-234:43;235-235:44;236-236:45;237-237:46;238-238:47;240-240:48;242-242:49;243-243:50", "", "", "", "40:39,41:9,265:52,266:9")]
[assembly: GoPositionMap("methodvalues.go", "methodvalues.cs", "ABkogtgACg6AgJKAgKSCgoCSgqSAgOiAgMaCgoKCkKCSkKCSkLKQkpCAkpCgkpCAgJKAgICSkICSkICSkJKQsKKQsICSkICQkqCAgKCAkpCgkpCAkpCAkpCAkpCgkoCQgJKAgKCSgICgkoCAoJKAgKCSgICgkoCAoJKCgoCSgJKAkpKCooKmkKCQkJKQgJCggJKCkLCSkKCSgpCwkoKCkJCSkJCSkA==", "37-37:1;52-52:1;53-53:2;54-54:3;55-55:4;56-56:5;57-57:6;58-58:7;59-59:8;60-60:9;61-61:10;62-62:11;63-63:12;64-64:13;65-65:14;66-66:15;67-67:16;68-68:17;69-69:18;70-70:19;71-71:20;72-72:21;73-73:22;74-74:23;75-75:24;76-76:25;77-77:26;78-78:27;81-81:28;82-82:29;83-83:30;84-90:31;91-91:32;91-91:32.1;92-92:33;92-92:33.1;94-94:34;95-95:35;97-97:36;100-100:37;101-101:38;102-102:39", "94=main.Num.Get;97=main.S.Sum;100=main.S.Sum;101=main.S.Sum;102=main.S.Sum", "", "", "55:41,56:9")]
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
    internal partial struct holder {}
    [GoBoxViews] internal partial struct inner {}
    [GoValueClone("v")] internal partial struct list<T> {}
    internal partial struct main_methods {}
    [GoBoxViews] [GoValueClone("line")] internal partial struct table {}
    public partial interface G<T> {}
    public partial interface Speaker {}
    public partial struct D {}
    public partial struct E {}
    public partial struct EP {}
    public partial struct H {}
    public partial struct Num {}
    public partial struct PT {}
    public partial struct S {}
    [GoBoxViews] [GoValueClone("a")] public partial struct node {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.list<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛlist;
[GoMethodHost(typeof(main_package.node)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛnode;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛlist {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool empty<T>(this ж<list<T>> Ꮡl, nint i) => main_package.empty⁔<T>(Ꮡl, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string name<T>(this ref list<T> l, nint i) => main_package.name⁔<T>(ref l, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T get<T>(this ref list<T> l, nint i) => main_package.get⁔<T>(ref l, i);
}
partial class mainᴛnode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void hotMethod(this ref node n) => main_package.hotMethod⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void star(this ref node n) => main_package.star⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void field(this ref node n) => main_package.field⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void nested(this ref node n) => main_package.nested⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Δslice(this ref node n) => main_package.Δslice⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void pointer(this ref node n) => main_package.pointer⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void whole(this ref node n) => main_package.whole⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Δarray(this ref node n) => main_package.Δarray⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void element(this ref node n) => main_package.element⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void sum(this ref node n) => main_package.sum⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compare(this ref node n) => main_package.compare⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void negate(this ref node n) => main_package.negate⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void paren(this ref node n) => main_package.paren⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void convert(this ref node n) => main_package.convert⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void str(this ref node n) => main_package.str⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void toAny(this ref node n) => main_package.toAny⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void length(this ref node n) => main_package.length⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void arrayLength(this ref node n) => main_package.arrayLength⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void guarded(this ж<node> Ꮡn) => main_package.guarded⁔(Ꮡn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void local(this ref node n) => main_package.local⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void localStar(this ref node n) => main_package.localStar⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void localVar(this ref node n) => main_package.localVar⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void localTyped(this ref node n) => main_package.localTyped⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void localLater(this ref node n) => main_package.localLater⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void blankVar(this ref node n) => main_package.blankVar⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void blankVar2(this ref node n) => main_package.blankVar2⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void tuple(this ref node n) => main_package.tuple⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void tupleMixed(this ref node n) => main_package.tupleMixed⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void tupleDefine(this ref node n) => main_package.tupleDefine⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void used(this ref node n) => main_package.used⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void inIf(this ref node n) => main_package.inIf⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void inIfInit(this ref node n) => main_package.inIfInit⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void inSwitch(this ref node n) => main_package.inSwitch⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void inSwitchDefault(this ref node n) => main_package.inSwitchDefault⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void inSwitchCases(this ref node n) => main_package.inSwitchCases⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void inFor(this ref node n) => main_package.inFor⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void closure(this ж<node> Ꮡn) => main_package.closure⁔(Ꮡn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void closureStar(this ж<node> Ꮡn) => main_package.closureStar⁔(Ꮡn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void deferred(this ж<node> Ꮡn) => main_package.deferred⁔(Ꮡn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> stored(this ж<node> Ꮡn) => main_package.stored⁔(Ꮡn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void set(this ref node n, nint v) => main_package.set⁔(ref n, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void repoint(this ж<node> Ꮡn, ж<node> Ꮡo) => main_package.repoint⁔(Ꮡn, Ꮡo);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void order(this ref node n) => main_package.order⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addrReceiver(this ж<node> Ꮡn) => main_package.addrReceiver⁔(Ꮡn);
}
// </MethodForwarders>
