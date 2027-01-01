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
using num = go.ForeignTermMethodConstraint.num_package;
// </ImportedTypeAliases>

using go;
using static go.ForeignTermMethodConstraint.arr_package;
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
[assembly: GoInlineConstraintLift("base", 0, "base_T")]
[assembly: GoInlineConstraintLift("builder", 0, "base_T")]
[assembly: GoInlineConstraintLift("newBase", 0, "base_T")]
[assembly: GoTypeAlias("Days", "go.ForeignTermMethodConstraint.arr_package.@base<go.ForeignTermMethodConstraint.num_package.Day, go.ForeignTermMethodConstraint.arr_package.base_TΔshapeDyn<go.ForeignTermMethodConstraint.num_package.Day, go.ForeignTermMethodConstraint.num_package.Day>>")]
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

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("arr.go", "arr.cs", "ABgW2KaglNKClKqkoAAKFKCCoNg=")]
// </GoSourcePositionMaps>

namespace go.ForeignTermMethodConstraint;

using static go.ForeignTermMethodConstraint.arr_package;
using num = go.ForeignTermMethodConstraint.num_package;

[GoPackage("arr")]
public static partial class arr_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoTypeArgs("T")] [GoValueClone("last")] internal partial struct builder<T, TΔbase_T> {}
    public partial interface base_T<T> {}
    [GoTypeArgs("T")] public partial struct @base<T, TΔbase_T> {}
    public partial struct DayBuilder {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignTermMethodConstraintꓸnum() => builtin.initPackage(typeof(go.ForeignTermMethodConstraint.num_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface base_TΔshape<TΔself, T> { static abstract T Next(TΔself self, nint p0); static abstract @string Text(TΔself self); }
    public readonly partial struct base_TΔshapeDyn<TΔself, T> : base_TΔshape<TΔself, T> { static global::System.Func<TΔself, nint, T> ᴛNext; public static T Next(TΔself self, nint p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛNext, typeof(TΔself), "Next")(self, p0); static global::System.Func<TΔself, @string> ᴛText; public static @string Text(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛText, typeof(TΔself), "Text")(self); }
    public readonly partial struct base_TΔshapeOf<TΔself, T> : base_TΔshape<TΔself, T> where TΔself : base_T<T> { public static T Next(TΔself self, nint p0) => self.Next(p0); public static @string Text(TΔself self) => self.Text(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(arr_package.@base<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class arrᴛbase;
[GoMethodHost(typeof(arr_package.builder<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class arrᴛbuilder;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class arrᴛbase {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static T At<T, TΔbase_T>(this ref @base<T, TΔbase_T> b, nint i) where T : /* num.Steps = Day | Week */ new() where TΔbase_T : struct, base_TΔshape<T, T> => arr_package.At⁔<T, TΔbase_T>(ref b, i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string /*s*/ Text<T, TΔbase_T>(this ref @base<T, TΔbase_T> b) where T : /* num.Steps = Day | Week */ new() where TΔbase_T : struct, base_TΔshape<T, T> => arr_package.Text⁔<T, TΔbase_T>(ref b);
}
partial class arrᴛbuilder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Append<T, TΔbase_T>(this ref builder<T, TΔbase_T> b, T v) where T : /* num.Steps = Day | Week */ new() where TΔbase_T : struct, base_TΔshape<T, T> => arr_package.Append⁔<T, TΔbase_T>(ref b, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T Last<T, TΔbase_T>(this ref builder<T, TΔbase_T> b) where T : /* num.Steps = Day | Week */ new() where TΔbase_T : struct, base_TΔshape<T, T> => arr_package.Last⁔<T, TΔbase_T>(ref b);
}
// </MethodForwarders>
