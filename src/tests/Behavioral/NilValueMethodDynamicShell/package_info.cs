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
[assembly: GoImplement(typeof(generic<>), typeof(namer))]
[assembly: GoImplement(typeof(generic<>), typeof(namer), ConstraintProxy = true)]
[assembly: GoImplement(typeof(go.go.nilvaluelib_package.FG<>), typeof(shower), ConstraintProxy = true)]
[assembly: GoImplement(typeof(go.go.nilvaluelib_package.FG<>), typeof(shower), Pointer = true)]
[assembly: GoImplement<@base, namer>]
[assembly: GoImplement<K, eventer>(ConstraintProxy = true)]
[assembly: GoImplement<K, eventer>(Pointer = true)]
[assembly: GoImplement<action, namer>(ConstraintProxy = true)]
[assembly: GoImplement<action, namer>]
[assembly: GoImplement<byPointer, namer>(ConstraintProxy = true)]
[assembly: GoImplement<cell, stringer>(Pointer = true)]
[assembly: GoImplement<derived, namer>(Pointer = true)]
[assembly: GoImplement<derived, namer>]
[assembly: GoImplement<embedsNamer, namer>(ConstraintProxy = true)]
[assembly: GoImplement<embedsNamer, namer>(Promoted = true)]
[assembly: GoImplement<embedsNamer, namer>]
[assembly: GoImplement<embedsPointer, namer>(ConstraintProxy = true)]
[assembly: GoImplement<embedsPointer, namer>]
[assembly: GoImplement<go.go.nilvaluelib_package.D, shower>(ConstraintProxy = true)]
[assembly: GoImplement<go.go.nilvaluelib_package.D, shower>(Pointer = true)]
[assembly: GoImplement<go.go.nilvaluelib_package.P, shower>(ConstraintProxy = true)]
[assembly: GoImplement<go.go.nilvaluelib_package.T, go.go.nilvaluelib_package.Shower>(ConstraintProxy = true)]
[assembly: GoImplement<go.go.nilvaluelib_package.T, shower>(ConstraintProxy = true)]
[assembly: GoImplement<go.go.nilvaluelib_package.T, shower>(Pointer = true)]
[assembly: GoImplement<go.time_package.Time, go.fmt_package.Stringer>(ConstraintProxy = true)]
[assembly: GoImplement<inner, namer>(ConstraintProxy = true)]
[assembly: GoImplement<inner, namer>]
[assembly: GoImplement<list, namer>(ConstraintProxy = true)]
[assembly: GoImplement<list, namer>]
[assembly: GoImplement<mine, go.go.nilvaluelib_package.Shower>(ConstraintProxy = true)]
[assembly: GoImplement<number, namer>(ConstraintProxy = true)]
[assembly: GoImplement<number, namer>]
[assembly: GoImplement<ord, namer>]
[assembly: GoImplement<ord, ordered<ord>>(ConstraintProxy = true)]
[assembly: GoImplement<outer, namer>(ConstraintProxy = true)]
[assembly: GoImplement<outer, namer>]
[assembly: GoImplement<overDerived, namer>(ConstraintProxy = true)]
[assembly: GoImplement<overDerived, namer>]
[assembly: GoImplement<pair, namer>(ConstraintProxy = true)]
[assembly: GoImplement<pair, namer>]
[assembly: GoImplement<shadows, namer>(ConstraintProxy = true)]
[assembly: GoImplement<shadows, namer>]
[assembly: GoImplement<table, namer>(ConstraintProxy = true)]
[assembly: GoImplement<table, namer>]
[assembly: GoImplement<time_package.Time, fmt_package.Stringer>(Pointer = true)]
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
[assembly: GoPositionMap("generic.go", "generic.cs", "AAweuLigyLjYoOiigpQAExoAChKgov6QksCAopCSwICiwKKQgpCCoILSgpQACAqQlIKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoIABhCUkA==", "93-93:1;94-94:2;95-95:3;96-96:4;97-97:5;98-98:6;99-99:7;100-100:8;101-101:9;102-102:10;103-103:11;104-104:12;105-105:13;106-106:14;107-107:15;108-108:16;109-109:17;110-110:18;111-111:19;112-112:20;113-113:21;114-114:22;115-115:23;116-116:24;117-117:25;118-118:26;119-119:27;120-120:28;121-121:29;122-122:30;123-126:31", "", "", "122:17")]
[assembly: GoPositionMap("main.go", "main.cs", "AA462AAKFNgADRKCgoKmgpaCgpSogpSklKiW2pbY2tj+2KKClKiClJSolJSCgpSSkpKCgpSClJKSkoKUgoKCgoKUkoKSgpKCkoKSlIKCgoKUkpKCgpKCkoKSlA==", "57-61:1;145-145:1;146-146:2;147-147:3;148-148:4;149-149:5;150-150:6;155-155:7;156-156:8;157-157:9;158-158:10;159-159:11;168-168:12;169-169:13;170-170:14;171-171:15;172-172:16;173-173:17;174-174:18;175-175:19;176-176:20;177-177:21;185-185:22;186-186:23;187-187:24;188-188:25;189-189:26;190-190:27;191-191:28;192-192:29;193-193:30;194-194:31", "", "", "", "53:39,54:9")]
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
    internal partial interface eventer {}
    internal partial interface namer {}
    internal partial interface ordered<T> {}
    internal partial interface pointerTo<E> {}
    internal partial interface shower {}
    internal partial interface stringer {}
    internal partial struct @base {}
    internal partial struct byPointer {}
    internal partial struct cell {}
    internal partial struct code {}
    internal partial struct derived {}
    internal partial struct embedsNamer {}
    internal partial struct embedsPointer {}
    internal partial struct fault {}
    internal partial struct faultOuter {}
    [GoValueClone("e")] internal partial struct generic<E> {}
    [GoTypeArgs("T")] [GoValueClone("v")] internal partial struct holder<T, TΔnamer> {}
    internal partial struct inner {}
    internal partial struct list {}
    internal partial struct mine {}
    internal partial struct number {}
    internal partial struct ord {}
    internal partial struct outer {}
    internal partial struct overDerived {}
    internal partial struct pair {}
    internal partial struct point {}
    internal partial struct quiet {}
    internal partial struct shadows {}
    internal partial struct table {}
    public partial struct K {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸnilvaluelib() => builtin.initPackage(typeof(global::go.go.nilvaluelib_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface namerΔshape<T> { static abstract @string Name(T self); }
    internal interface pointerToΔshape<T, E> { static abstract @string Name(T self); }
    internal readonly partial struct byPointerжpointerToΔshape : pointerToΔshape<ж<byPointer>, byPointer> { public static @string Name(ж<byPointer> self) => self.Name(); }
    internal readonly partial struct innerжnamerΔshape : namerΔshape<ж<inner>> { public static @string Name(ж<inner> self) => global::go.GoReflect.ValueMethodRecv(self, "Name").Name(); }
    internal readonly partial struct innerжpointerToΔshape : pointerToΔshape<ж<inner>, inner> { public static @string Name(ж<inner> self) => global::go.GoReflect.ValueMethodRecv(self, "Name").Name(); }
    internal readonly partial struct namerΔshapeOf<T> : namerΔshape<T> where T : namer { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct pointerToΔshapeOf<T, E> : pointerToΔshape<T, E> where T : pointerTo<E> { public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}
