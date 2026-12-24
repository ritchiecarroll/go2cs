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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<A3, putter>]
[assembly: GoImplement<coords, keyed>]
[assembly: GoImplement<coords, narrow>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cell<>))]
[assembly: GoFieldAccess(typeof(Stack<>))]
[assembly: GoFieldAccess(typeof(Wrap<>))]
[assembly: GoFieldAccess(typeof(keyedSlot<>))]
[assembly: GoFieldAccess(typeof(slot<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("constraint.go", "constraint.cs", "AC9QoKKgAA8SwICkwoKCpqKCgoKmooKCgoKmooKCgoKCggAKFMKCgoKCgoKCpqCAgKSCgJKCgoKCgoKCgoI=", "104-104:1")]
[assembly: GoPositionMap("main.go", "main.cs", "ABMugpKggKSQtJSCgqaUlKCklIKCopSmgoKCppSigqbCgoLqgtigpKCkwoKCAAgMkJTAppC8lMKCqtKCgpSmwoKUzoCApKDolKCkpIKCpqKCpsKCgoKUgoKClKqUgICkgoKmooKCpqKCgqaigoKUqKKCgoKUpqKCpqKCpqKklIKqsqSClIKmsqSCgpSoooKigqSCgpSmlqKCooKkgoKU7KKCooKkgoKUpqKCooKkgoKUyrDswoKClKKCkoKW0oKClKaUwoKClKyCgoKylKaCgqKU6oKCopSmgoKCgpSCgoKUgoKClIKClIKCgoKUgoKClIKCgpSCgoKUgoKClIKCgpSCgoKUgoKClJaCgoKCgpaCgoKCgoKUgoKCgoKClIKCgoKCgpaCgoKWgoKCgoKCgoKCloKCgpSCgpSCgoKClIKCgpSCkoKUgoKCgpSCgpSCgICAkIKCkIKUgoKCgoKClIKCgpSCoJKClIKCgpSCgoKUgoKUgoKClIKSgoKUgoKAgICSgpyCgoKCgoKClIKCgpSCgoKCgoKClIKCgoKCgoKUgoKCgoKCgoKCgpSCgoKCgoKUgoKAkoKCkJKClIKCgpSCgoKCgoKUgoKClJQ=", "252-252:1;268-268:1;284-284:1;297-297:1;511-511:1;526-528:2;545-545:3;569-569:4;576-576:5;638-638:6;641-641:7")]
[assembly: GoPositionMap("wholeassign.go", "wholeassign.cs", "ABkwsoKCprKCgqaygoKmsoKCpqKCgqaygoKmgoKCgqaCgoKCprKCgoKmspKCprKCgpSmspKCgriigrSmooKCprKCgqbSgoKmsoKCprKCgoKmwoKClKbCkoKUkoKUgqagpLKygqagtMKSkoKCpoKCgoKCgoKCAAkU0oKCptKCgqbSgoKmwoKCpuKCgpSm4qKClJKClKbApNKygrKCpoKCgoKCgoKSkg==", "96-100:1;150-153:1;154-157:2;173-176:1;181-181:1;231-234:1;235-238:2;253-253:1;253-253:2;254-254:3;254-254:4;255-255:5;255-255:6", "165=main.bay[...].shown;245=main.gate[...].shown;247=main.gate[...].shown", "128=Invoke/1/1/4;211=Invoke/1/1/3;255=Invoke/1/1/3;346=Invoke/1/1/3;352=Invoke/1/1/3", "258:27")]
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
    internal partial interface integers<ΔT> {}
    internal partial interface integersTwice<ΔT> {}
    internal partial interface keyed {}
    internal partial interface labeled {}
    internal partial interface narrow {}
    internal partial interface putter {}
    internal partial interface sized {}
    internal partial interface sizedKey {}
    [GoValueClone("V")] internal partial struct bay<E> {}
    internal partial struct cell {}
    internal partial struct coords {}
    [GoValueClone("V")] internal partial struct gate<E> {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct keyedSlot<S> {}
    [GoValueClone("at")] internal partial struct mark {}
    [GoValueClone("s")] internal partial struct rack<E> {}
    [GoValueClone("v")] internal partial struct setter<T> {}
    internal partial struct sharing<S> {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct slot<S> {}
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
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
