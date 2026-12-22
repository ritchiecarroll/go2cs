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
[assembly: GoDynamicTypeLift("696e746572666163657b4c6576656c282920696e743b20466f726569676e556e6578706f7274656450726f6d6f74696f6e2f6c69622e43616c6c4f7074696f6e7d", "main_anonymous")]
[assembly: GoDynamicTypeLift("7374727563747b466f726569676e556e6578706f7274656450726f6d6f74696f6e2f6c69622e4e616d65644f7074696f6e7d", "main_options")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(EmptyCallOption), "after", "ΔEmptyCallOption")]
[assembly: GoForeignPromotion(typeof(EmptyCallOption), "before", "ΔEmptyCallOption")]
[assembly: GoForeignPromotion(typeof(NamedOption), "after", "ΔNamedOption")]
[assembly: GoForeignPromotion(typeof(NamedOption), "before", "ΔNamedOption")]
[assembly: GoForeignPromotion(typeof(cell), "get", "Box")]
[assembly: GoForeignPromotion(typeof(cell), "set", "Box", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(counting), "after", "CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(counting), "before", "CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(elsewhere), "after", "Option.NamedOption")]
[assembly: GoForeignPromotion(typeof(elsewhere), "before", "Option.NamedOption")]
[assembly: GoForeignPromotion(typeof(go.ForeignUnexportedPromotion.mid_package.Counted), "after", "CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(go.ForeignUnexportedPromotion.mid_package.Counted), "before", "CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(go.ForeignUnexportedPromotion.mid_package.Deep), "after", "Option.NamedOption")]
[assembly: GoForeignPromotion(typeof(go.ForeignUnexportedPromotion.mid_package.Deep), "before", "Option.NamedOption")]
[assembly: GoForeignPromotion(typeof(go.ForeignUnexportedPromotion.mid_package.Option), "after", "NamedOption")]
[assembly: GoForeignPromotion(typeof(go.ForeignUnexportedPromotion.mid_package.Option), "before", "NamedOption")]
[assembly: GoForeignPromotion(typeof(inFunction_option<>), "after", "NamedOption")]
[assembly: GoForeignPromotion(typeof(inFunction_option<>), "before", "NamedOption")]
[assembly: GoForeignPromotion(typeof(inner), "after", "CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(inner), "before", "CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(leveled), "after", "Option.NamedOption")]
[assembly: GoForeignPromotion(typeof(leveled), "before", "Option.NamedOption")]
[assembly: GoForeignPromotion(typeof(main_options), "after", "NamedOption")]
[assembly: GoForeignPromotion(typeof(main_options), "before", "NamedOption")]
[assembly: GoForeignPromotion(typeof(main_type), "after", "NamedOption")]
[assembly: GoForeignPromotion(typeof(main_type), "before", "NamedOption")]
[assembly: GoForeignPromotion(typeof(named), "after", "NamedOption")]
[assembly: GoForeignPromotion(typeof(named), "before", "NamedOption")]
[assembly: GoForeignPromotion(typeof(pair<>), "get", "Box")]
[assembly: GoForeignPromotion(typeof(pair<>), "set", "Box", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(quiet), "after", "Quiet", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(quiet), "before", "Quiet", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(quietShared), "after", "Quiet", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(quietShared), "before", "Quiet", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(renamed), "after", "inner.CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(renamed), "before", "inner.CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(retryOption), "after", "EmptyCallOption")]
[assembly: GoForeignPromotion(typeof(retryOption), "before", "EmptyCallOption")]
[assembly: GoForeignPromotion(typeof(shared), "after", "CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(shared), "before", "CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(sided), "label", "Labels", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(sided), "sides", "Sides")]
[assembly: GoForeignPromotion(typeof(square), "join", "Square")]
[assembly: GoForeignPromotion(typeof(square), "sides", "Square")]
[assembly: GoForeignPromotion(typeof(square), "split", "Square")]
[assembly: GoForeignPromotion(typeof(square), "string", "Square")]
[assembly: GoForeignPromotion(typeof(tagged<>), "after", "NamedOption")]
[assembly: GoForeignPromotion(typeof(tagged<>), "before", "NamedOption")]
[assembly: GoForeignPromotion(typeof(throughPointer), "after", "inner.CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(throughPointer), "before", "inner.CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(twoLevels), "after", "inner.CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(twoLevels), "before", "inner.CountingOption", PointerReceiver = true)]
[assembly: GoForeignPromotion(typeof(viaAlias), "after", "alias")]
[assembly: GoForeignPromotion(typeof(viaAlias), "before", "alias")]
[assembly: GoImplement(typeof(inFunction_option<>), typeof(go.ForeignUnexportedPromotion.lib_package.CallOption))]
[assembly: GoImplement(typeof(inFunction_option<>), typeof(go.ForeignUnexportedPromotion.lib_package.CallOption), Pointer = true)]
[assembly: GoImplement(typeof(inFunction_option<>), typeof(go.ForeignUnexportedPromotion.lib_package.Preparer))]
[assembly: GoImplement(typeof(inFunction_option<>), typeof(go.ForeignUnexportedPromotion.lib_package.Preparer), Pointer = true)]
[assembly: GoImplement(typeof(pair<>), typeof(go.ForeignUnexportedPromotion.lib_package.Cell), Pointer = true)]
[assembly: GoImplement(typeof(pair<>), typeof(go.ForeignUnexportedPromotion.lib_package.Getter))]
[assembly: GoImplement(typeof(pair<>), typeof(go.ForeignUnexportedPromotion.lib_package.Getter), Pointer = true)]
[assembly: GoImplement(typeof(tagged<>), typeof(go.ForeignUnexportedPromotion.lib_package.CallOption))]
[assembly: GoImplement(typeof(tagged<>), typeof(go.ForeignUnexportedPromotion.lib_package.CallOption), Pointer = true)]
[assembly: GoImplement(typeof(tagged<>), typeof(go.ForeignUnexportedPromotion.lib_package.Preparer))]
[assembly: GoImplement(typeof(tagged<>), typeof(go.ForeignUnexportedPromotion.lib_package.Preparer), Pointer = true)]
[assembly: GoImplement<EmptyCallOption, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<EmptyCallOption, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<EmptyCallOption, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<EmptyCallOption, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<NamedOption, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<NamedOption, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<NamedOption, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<NamedOption, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<cell, go.ForeignUnexportedPromotion.lib_package.Cell>(Pointer = true)]
[assembly: GoImplement<cell, go.ForeignUnexportedPromotion.lib_package.Getter>(Pointer = true)]
[assembly: GoImplement<cell, go.ForeignUnexportedPromotion.lib_package.Getter>]
[assembly: GoImplement<counting, go.ForeignUnexportedPromotion.lib_package.CallOption>(ConstraintProxy = true)]
[assembly: GoImplement<counting, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<counting, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<elsewhere, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<elsewhere, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<elsewhere, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<elsewhere, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<go.ForeignUnexportedPromotion.mid_package.Counted, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<go.ForeignUnexportedPromotion.mid_package.Counted, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<go.ForeignUnexportedPromotion.mid_package.Deep, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<go.ForeignUnexportedPromotion.mid_package.Option, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<go.ForeignUnexportedPromotion.mid_package.Option, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<inner, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<inner, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<leveled, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<leveled, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<leveled, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<leveled, local>(Pointer = true)]
[assembly: GoImplement<leveled, local>]
[assembly: GoImplement<leveled, main_anonymous>(Pointer = true)]
[assembly: GoImplement<main_options, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<main_type, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<named, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<named, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<named, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<named, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<pair<@string>, go.ForeignUnexportedPromotion.lib_package.Cell>(Pointer = true)]
[assembly: GoImplement<pair<bool>, go.ForeignUnexportedPromotion.lib_package.Getter>]
[assembly: GoImplement<quiet, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<quiet, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<quietShared, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<quietShared, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<quietShared, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<quietShared, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<renamed, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<renamed, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<retryOption, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<retryOption, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<retryOption, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<retryOption, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<shared, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<shared, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<shared, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<shared, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<sided, go.ForeignUnexportedPromotion.lib_package.Sided>(Pointer = true)]
[assembly: GoImplement<sided, go.ForeignUnexportedPromotion.lib_package.Sided>]
[assembly: GoImplement<square, go.ForeignUnexportedPromotion.lib_package.Shape>(Pointer = true)]
[assembly: GoImplement<square, go.ForeignUnexportedPromotion.lib_package.Shape>]
[assembly: GoImplement<tagged<bool>, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<throughPointer, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<throughPointer, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<throughPointer, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<throughPointer, go.ForeignUnexportedPromotion.lib_package.Preparer>]
[assembly: GoImplement<twoLevels, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<twoLevels, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<viaAlias, go.ForeignUnexportedPromotion.lib_package.CallOption>(Pointer = true)]
[assembly: GoImplement<viaAlias, go.ForeignUnexportedPromotion.lib_package.CallOption>]
[assembly: GoImplement<viaAlias, go.ForeignUnexportedPromotion.lib_package.Preparer>(Pointer = true)]
[assembly: GoImplement<viaAlias, go.ForeignUnexportedPromotion.lib_package.Preparer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(counting))]
[assembly: GoFieldAccess(typeof(pair<>))]
[assembly: GoFieldAccess(typeof(twoLevels))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABYuACM0ACVKlKKC9qIAAhCCABMGgoKkgoKSlIKClIKClJSCgoKUlIKUgpSUgoKUgoKUgpSClIKUgoKUgoKUiJSCgoKCgpSCgoKUgJKC", "183-183:1", "", "", "", "214:40,215:9")]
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
    internal partial interface local {}
    internal partial interface main_anonymous {}
    internal partial struct cell {}
    [GoBoxViews] internal partial struct counting {}
    internal partial struct elsewhere {}
    [GoLocalName("option")] [GoValueClone("tag")] internal partial struct inFunction_option<T> {}
    internal partial struct inner {}
    internal partial struct leveled {}
    internal partial struct main_options {}
    internal partial struct main_type {}
    [GoValueClone("Box", "second")] internal partial struct pair<T> {}
    internal partial struct quiet {}
    internal partial struct quietShared {}
    internal partial struct renamed {}
    internal partial struct retryOption {}
    internal partial struct shared {}
    internal partial struct sided {}
    internal partial struct square {}
    [GoValueClone("tag")] internal partial struct tagged<T> {}
    internal partial struct throughPointer {}
    [GoBoxViews] internal partial struct twoLevels {}
    internal partial struct viaAlias {}
    public partial struct EmptyCallOption {}
    public partial struct NamedOption {}
    public partial struct named {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignUnexportedPromotionꓸlib() => builtin.initPackage(typeof(ForeignUnexportedPromotion.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignUnexportedPromotionꓸmid() => builtin.initPackage(typeof(ForeignUnexportedPromotion.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.square)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛsquare;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛsquare {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @string(this square _) => main_package.string⁔(_);
}
// </MethodForwarders>
