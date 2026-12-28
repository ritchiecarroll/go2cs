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
[assembly: GoImplement(typeof(go.WitnessGenericInterface.lib_package.HandlerFunc<>), typeof(go.WitnessGenericInterface.lib_package.Handler<>))]
[assembly: GoImplement(typeof(go.WitnessGenericInterface.lib_package.Mem<,>), typeof(go.WitnessGenericInterface.lib_package.Lister<>), Pointer = true, InterfaceArguments = new[] { 0 })]
[assembly: GoImplement<chained, go.WitnessGenericInterface.lib_package.Chain<ж<pod>>>(Pointer = true)]
[assembly: GoImplement<item, go.WitnessGenericInterface.lib_package.Object>]
[assembly: GoImplement<item, named>]
[assembly: GoImplement<printing, go.WitnessGenericInterface.ctrl_package.Reconciler<item>>]
[assembly: GoImplement<printing, go.WitnessGenericInterface.lib_package.Handler<item>>]
[assembly: GoImplement<printing, go.WitnessGenericInterface.lib_package.Lister<item>>(Pointer = true)]
[assembly: GoImplement<printing, go.WitnessGenericInterface.lib_package.Printer<item>>]
[assembly: GoImplement<printing, go.WitnessGenericInterface.lib_package.Sink<item>>]
[assembly: GoImplement<printing, local<item>>]
[assembly: GoImplement<renaming, go.WitnessGenericInterface.ctrl_package.Reconciler<ж<pod>>>(Pointer = true)]
[assembly: GoImplement<renaming, go.WitnessGenericInterface.lib_package.Handler<ж<pod>>>(Pointer = true)]
[assembly: GoImplement<renaming, go.WitnessGenericInterface.lib_package.Lister<ж<pod>>>(Pointer = true)]
[assembly: GoImplement<renaming, go.WitnessGenericInterface.lib_package.Printer<ж<pod>>>(Pointer = true)]
[assembly: GoImplement<renaming, local<ж<pod>>>(Pointer = true)]
[assembly: GoImplement<shouting, go.WitnessGenericInterface.lib_package.Maker<cfg>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(cfg))]
[assembly: GoFieldAccess(typeof(largeHolder))]
[assembly: GoFieldAccess(typeof(pod))]
[assembly: GoFieldAccess(typeof(renaming))]
[assembly: GoFieldAccess(typeof(smallHolder))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("adapters.go", "adapters.cs", "AA0YgoK4ooKmgoKAkoCkgpSCgpSUgoKClIKCgpSCgoI=", "25-25:1;26-26:2")]
[assembly: GoPositionMap("main.go", "main.cs", "AA0YgtiCgpSUgoLqkoCA6IKUgoKClIKUgpSCgpSCgoKUgpSUgpSCgoI=")]
[assembly: GoPositionMap("pointers.go", "pointers.cs", "AA0agtiigpSSoKKggAAREsKCpoKClIKCgoKkgoKkgoKClIKCgg==")]
[assembly: GoPositionMap("setters.go", "setters.cs", "AAwYgsiUgoKCkg==")]
[assembly: GoPositionMap("siblings.go", "siblings.cs", "ABEisoKCgpSCgoKU6oLYgtiC2IKUgoKClIKC")]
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
    internal partial interface key {}
    internal partial interface keyHolder<E> {}
    internal partial interface local<T> {}
    internal partial interface named {}
    internal partial struct @fixed {}
    internal partial struct cfg {}
    internal partial struct chained {}
    internal partial struct item {}
    [GoBoxViews] internal partial struct largeHolder {}
    internal partial struct largeKey {}
    [GoTypeArgs("T")] internal partial struct localHolder<T, TΔnamed> {}
    internal partial struct pod {}
    internal partial struct printing {}
    internal partial struct renaming {}
    internal partial struct shouting {}
    [GoBoxViews] internal partial struct smallHolder {}
    internal partial struct smallKey {}
    internal partial struct steps {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessGenericInterfaceꓸctrl() => builtin.initPackage(typeof(WitnessGenericInterface.ctrl_package));
    [GoInit] internal static void initᴛᴛimportꓸWitnessGenericInterfaceꓸlib() => builtin.initPackage(typeof(WitnessGenericInterface.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface keyHolderΔshape<T, E> { static abstract @string ID(T self); static abstract E Key(T self); }
    internal interface keyΔshape<T> { static abstract slice<byte> Bytes(T self); static abstract @string Seal(T self, @string text); }
    internal interface namedΔshape<T> { static abstract @string Name(T self); }
    internal readonly partial struct keyHolderΔshapeOf<T, E> : keyHolderΔshape<T, E> where T : keyHolder<E> { public static @string ID(T self) => self.ID(); public static E Key(T self) => self.Key(); }
    internal readonly partial struct keyΔshapeOf<T> : keyΔshape<T> where T : key { public static slice<byte> Bytes(T self) => self.Bytes(); public static @string Seal(T self, @string text) => self.Seal(text); }
    internal readonly partial struct largeHolderжkeyHolderΔshape : keyHolderΔshape<ж<largeHolder>, ж<largeKey>> { public static @string ID(ж<largeHolder> self) => self.ID(); public static ж<largeKey> Key(ж<largeHolder> self) => self.Key(); }
    internal readonly partial struct largeKeyжkeyΔshape : keyΔshape<ж<largeKey>> { public static slice<byte> Bytes(ж<largeKey> self) => self.Bytes(); public static @string Seal(ж<largeKey> self, @string text) => self.Seal(text); }
    internal readonly partial struct namedΔshapeOf<T> : namedΔshape<T> where T : named { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct podжnamedΔshape : namedΔshape<ж<pod>> { public static @string Name(ж<pod> self) => self.Name(); }
    internal readonly partial struct smallHolderжkeyHolderΔshape : keyHolderΔshape<ж<smallHolder>, ж<smallKey>> { public static @string ID(ж<smallHolder> self) => self.ID(); public static ж<smallKey> Key(ж<smallHolder> self) => self.Key(); }
    internal readonly partial struct smallKeyжkeyΔshape : keyΔshape<ж<smallKey>> { public static slice<byte> Bytes(ж<smallKey> self) => self.Bytes(); public static @string Seal(ж<smallKey> self, @string text) => self.Seal(text); }
    // </ShapeWitnesses>
}
