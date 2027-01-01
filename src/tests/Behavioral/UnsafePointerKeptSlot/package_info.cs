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
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(A))]
[assembly: GoFieldAccess(typeof(M))]
[assembly: GoFieldAccess(typeof(W))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(msg))]
[assembly: GoFieldAccess(typeof(node))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 582, 9, 0)]
[assembly: GoBoundedGoroutine("otherview.cs", 92, 13, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABkygoKCpoKUlJaCgoKUgoKCABUoooKCgoIACA4ADBqgpJSgpKKCgqaigqaigoKmooKmooKmooKmsqKmooKClKaygoKmooKmooKCABIGgrKWgoKCgpSCgoKCgoKClIKCgpSCgoKCgoKCpIKygoKUgoKSlIKCgpSCgoKUgoKCgpSCgoKClIKCgoKCgoK0goKCgpSCgoKClIKCgoKUgoKClIKygsKUgrKCwpSCsoKClIKClIKClIKClIKClIKClIKClIKCgoKUgrKCgpSCgoKkgoKClIKClIKCloKCgpSCgoKCgpSCgoKUgoKClIKCgpSCgpSCgoKUgoKCgpSCgoKCgpSCgoKylJSCgoKClIKCgoKUgoKCgpSCgoKkgrKCgpSCsoKCgpSCgoKUgoKClIKCgoKClIKCgoKUgoKClIKCgpSCgoKCgpSCgoKClIKCgpSCgoKUgoKCgqCAkoKUgqaGgoKUhg==", "26-30:1;136-139:1;165-170:1;171-179:2;180-184:3;185-193:4;194-199:5;200-204:6;205-209:7;210-214:8;215-220:9;221-226:10;227-235:11;236-241:12;242-247:13;248-253:14;254-258:15;259-264:16;265-270:17;271-276:18;277-280:19;281-284:20;285-288:21;289-292:22;293-296:23;297-300:24;301-306:25;307-312:26;313-317:27;318-322:28;323-326:29;327-330:30;332-336:31;337-343:32;344-348:33;349-353:34;354-358:35;359-362:36;363-367:37;368-373:38;374-380:39;381-388:40;389-394:41;395-400:42;401-406:43;407-411:44;412-417:45;413-413:45.1;413-413:45.2;418-424:46;425-429:47;430-434:48;435-441:49;442-447:50;448-452:51;453-457:52;458-464:53;465-470:54;471-475:55;476-480:56;481-488:57;485-485:57.1;490-492:58;493-495:59;496-499:60;500-502:61", "", "169=Invoke/1/1/3", "", "27:39,28:9")]
[assembly: GoPositionMap("otherview.go", "otherview.cs", "ABUmgoKCpoLSgoKCgoKCgpSCgoKCgoKClIKCgoKCgoKCgoKCgpSCgoKCgoKigpSCgoKCkoKCgoKygoKCgoKUppSC", "27-35:1;36-44:2;45-58:3;59-68:4;69-93:5;78-89:5.1")]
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
    [GoBoxViews] internal partial struct holder {}
    internal partial struct holder2 {}
    internal partial struct main_v {}
    internal partial struct main_vᴛ1 {}
    internal partial struct main_vᴛ2 {}
    internal partial struct main_vᴛ3 {}
    [GoBoxViews] internal partial struct msg {}
    internal partial struct node {}
    internal partial struct pair {}
    internal partial struct pointer {}
    internal partial struct slots {}
    public partial struct A {}
    public partial struct B {}
    public partial struct Enum {}
    public partial struct M {}
    public partial struct N {}
    public partial struct W {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.pointer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛpointer;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛpointer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void set(this pointer p, unsafe_package.Pointer v) => main_package.set⁔(p, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static unsafe_package.Pointer get(this pointer p) => main_package.get⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool setIfNil(this pointer p, unsafe_package.Pointer v) => main_package.setIfNil⁔(p, v);
}
// </MethodForwarders>
